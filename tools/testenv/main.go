// Command testenv bootstraps only the disposable VM started by scripts/chr.sh.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-routeros/routeros/v3"
)

func connect(address, password string) (*routeros.Client, error) {
	deadline := time.Now().Add(3 * time.Minute)
	var err error
	for time.Now().Before(deadline) {
		var client *routeros.Client
		client, err = routeros.DialTimeout(address, "admin", password, 5*time.Second)
		if err == nil {
			return client, nil
		}
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("waiting for disposable CHR at %s: %w", address, err)
}

func run(client *routeros.Client, command ...string) error {
	_, err := client.RunArgs(command)
	if err != nil {
		return fmt.Errorf("%s: %w", command[0], err)
	}
	return nil
}

func prepare() error {
	password, version := os.Getenv("ROS_PASSWORD"), os.Getenv("ROS_VERSION")
	if password == "" || version == "" {
		return fmt.Errorf("ROS_PASSWORD and ROS_VERSION must be set")
	}
	// Fixed loopback addresses deliberately prevent this tool from targeting
	// a real router through a developer's normal ROS_HOSTURL configuration.
	bootstrap, err := connect("127.0.0.1:18727", "")
	if err != nil {
		return err
	}
	defer bootstrap.Close()
	if err := run(bootstrap, "/ip/address/add", "=address=10.0.3.15/24", "=interface=ether5"); err != nil {
		return err
	}
	if err := run(bootstrap, "/user/set", "=numbers=admin", "=password="+password); err != nil {
		return err
	}

	client, err := connect("127.0.0.1:18728", password)
	if err != nil {
		return err
	}
	defer client.Close()
	reply, err := client.Run("/system/resource/print")
	if err != nil {
		return err
	}
	if len(reply.Re) != 1 {
		return fmt.Errorf("unexpected system resource response")
	}
	actual := strings.Fields(reply.Re[0].Map["version"])
	if len(actual) == 0 || actual[0] != version {
		return fmt.Errorf("CHR is not running expected RouterOS %s", version)
	}
	log.Printf("Preparing RouterOS %s on dedicated ether5 management interface", version)
	commands := [][]string{
		{"/certificate/add", "=name=ci-ssl", "=common-name=localhost", "=key-size=prime256v1"},
		{"/certificate/sign", "=numbers=ci-ssl"},
		{"/ip/service/set", "=numbers=www-ssl", "=disabled=no", "=certificate=ci-ssl"},
		{"/ip/service/set", "=numbers=api-ssl", "=disabled=no", "=certificate=ci-ssl"},
		{"/interface/bridge/add", "=name=bridge"},
		{"/ip/pool/add", "=name=dhcp", "=ranges=192.168.88.100-192.168.88.200"},
		{"/interface/wireguard/add", "=name=wg1"},
		{"/interface/list/add", "=name=list"},
	}
	for _, command := range commands {
		if err := run(client, command...); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := prepare(); err != nil {
		log.Fatal(err)
	}
}
