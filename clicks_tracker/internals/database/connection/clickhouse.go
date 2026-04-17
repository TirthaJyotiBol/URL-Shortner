package connection

import (
    "context"
    "fmt"
    "github.com/ClickHouse/clickhouse-go/v2"
    "time"
)

func connectionHelper(opts *clickhouse.Options) (clickhouse.Conn, error) {
    conn, err := clickhouse.Open(opts)
    if err != nil {
        return nil, fmt.Errorf("clickhouse connection failed: %w", err)
    }

    ctx := context.Background()
    if err := conn.Ping(ctx); err != nil {
        return nil, fmt.Errorf("clickhouse ping failed: %w", err)
    }

    return conn, nil
}

func ClickhouseClicksConnection() (clickhouse.Conn, error) {
	host:= "localhost:9000"
    opts := &clickhouse.Options{
        Addr: []string{host},
        Auth: clickhouse.Auth{
            Database: "shortner_url",
            Username: "default",
            Password: "",
        },
        DialTimeout: 5 * time.Second,
    }

    return connectionHelper(opts)
}