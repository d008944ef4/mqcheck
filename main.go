// Command mqcheck reports whether a RabbitMQ broker accepts an AMQP connection.
//
//	mqcheck -host rabbitmq.example.com -port 5672 -user guest [-vhost /] [-tls]
package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"golang.org/x/term"
)

func main() {
	host := flag.String("host", "localhost", "broker host")
	port := flag.Int("port", 5672, "broker port")
	user := flag.String("user", "guest", "username")
	vhost := flag.String("vhost", "/", "virtual host")
	useTLS := flag.Bool("tls", false, "connect with amqps")
	timeout := flag.Duration("timeout", 10*time.Second, "dial timeout")
	flag.Parse()

	fmt.Fprintf(os.Stderr, "Password for %s: ", *user)
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		fail("read password", err)
	}

	scheme := "amqp"
	if *useTLS {
		scheme = "amqps"
	}
	// url.URL escapes the credentials and vhost, so passwords with '@' or '/' work.
	uri := url.URL{
		Scheme: scheme,
		User:   url.UserPassword(*user, string(password)),
		Host:   *host + ":" + strconv.Itoa(*port),
		Path:   "/" + *vhost,
	}

	conn, err := amqp.DialConfig(uri.String(), amqp.Config{Dial: amqp.DefaultDial(*timeout)})
	if err != nil {
		fail("connect", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		fail("open channel", err)
	}
	defer ch.Close()

	props := conn.Properties
	fmt.Printf("OK: connected to %s:%d vhost %q as %s (%v %v)\n",
		*host, *port, *vhost, *user, props["product"], props["version"])
}

func fail(step string, err error) {
	fmt.Fprintf(os.Stderr, "FAIL: %s: %v\n", step, err)
	os.Exit(1)
}
