// package config
package config

import (
	"context"
	"crypto/tls"
	"log"
	"net"
	"net/url"
	"os"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func InitRedis() {
	if rawURL := os.Getenv("VALKEY_URL"); rawURL != "" {
		u, err := url.Parse(rawURL)
		if err != nil {
			log.Fatalf("config: VALKEY_URL invalid: %v", err)
		}

		pass, _ := u.User.Password()
		host, _, _ := net.SplitHostPort(u.Host)

		Redis = redis.NewClient(&redis.Options{
			Addr:     u.Host,
			Username: u.User.Username(),
			Password: pass,
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
				ServerName: host,
			},
		})
	} else {
		// Fallback: lokal/dev
		addr := os.Getenv("REDIS_ADDR")
		if addr == "" {
			addr = "127.0.0.1:6379"
		}
		user := os.Getenv("REDIS_USERNAME") // opsional
		pass := os.Getenv("REDIS_PASSWORD") // opsional

		Redis = redis.NewClient(&redis.Options{
			Addr:     addr,
			Username: user,
			Password: pass,
		})
	}

	if err := Redis.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}
}
