package main

import (
	"borealis/api"
	"borealis/toolkit"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	o := toolkit.CreateOrchestrator()

	configPath := flag.String("config", "", "файл конфигурации ядра.")

	flag.Parse()

	if *configPath == "" {
		fmt.Println("не указан путь к файлу конфигурации")
		os.Exit(1)
	}

	err := o.LoadConfig(*configPath)
	if err != nil {
		fmt.Println("не удалось загрузить конфигурацию ядра")
		var coreErr *toolkit.CoreError
		if errors.As(err, &coreErr) {
			fmt.Println(coreErr.Message)
			fmt.Println(coreErr.Error())
			os.Exit(1)
		}
		fmt.Println("непредвиденное поведение ядра")
		fmt.Println(err.Error())
		os.Exit(1)
	}

	_, err = os.Stat(o.Config.HostsParameters.Path)
	if err == nil {
		err = o.LoadHostsParameters()
		if err != nil {
			fmt.Println("не удалось загрузить параметры хостов")
			var coreErr *toolkit.CoreError
			if errors.As(err, &coreErr) {
				fmt.Println(coreErr.Message)
				fmt.Println(coreErr.Error())
				os.Exit(1)
			}
			fmt.Println("непредвиденное поведение ядра")
			fmt.Println(err.Error())
			os.Exit(1)
		}
	}

	_, err = os.Stat(o.Config.Socket.Path)
	if err == nil {
		err = os.Remove(o.Config.Socket.Path)
		if err != nil {
			fmt.Println("не удалось освободить файл сокета сервера")
			fmt.Println(err)
		}
	}

	listener, err := net.Listen("unix", o.Config.Socket.Path)
	if err != nil {
		fmt.Println("не удалось подключиться к сокету сервера")
		fmt.Println(err.Error())
		os.Exit(1)
	}

	err = os.Chmod(o.Config.Socket.Path, 0600)
	if err != nil {
		fmt.Println("не удалось установить права доступа к сокету сервера")
		fmt.Println(err.Error())
		os.Exit(1)
	}

	r := api.CreateRouter(o)

	server := &http.Server{
		Handler: r,
	}

	go func() {
		err = server.Serve(listener)
		if err != nil && err != http.ErrServerClosed {
			fmt.Println("ошибка HTTP-сервера")
			fmt.Println(err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	<-quit

	context, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err = server.Shutdown(context)
	if err != nil {
		fmt.Println("не удалось остановить HTTP-сервер")
		fmt.Println(err)
	}

	err = o.SaveHostsParameters()
	if err != nil {
		fmt.Println("не удалось сохранить параметры хостов")
		var coreErr *toolkit.CoreError
		if errors.As(err, &coreErr) {
			fmt.Println(coreErr.Message)
			fmt.Println(coreErr.Error())
		} else {
			fmt.Println("непредвиденное поведение ядра")
			fmt.Println(err.Error())
		}

	}

	var wg sync.WaitGroup
	for _, clusterName := range o.GetClusters() {
		for _, hostName := range o.GetClusterHosts(clusterName) {
			if o.HostConnected(clusterName, hostName) {
				wg.Add(1)
				go func() {
					defer wg.Done()
					result := o.DisconnectHost(clusterName, hostName)
					if result.Code != 200 {
						fmt.Printf("не удалось отключить хост %s кластера %s", hostName, clusterName)
						fmt.Println(result.Details)
					}
				}()
			}
		}
	}

	wg.Wait()
}
