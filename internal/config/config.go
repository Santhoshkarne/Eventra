
package config

import (
    "os"
    "strconv"
     "fmt"
    "net"
    "net/url"
)

type Config struct {
    AppPort string

    DBHost     string
    DBPort     string
    DBName     string
    DBUser     string
    DBPassword string
}

func Load() (*Config, error) {

    dbPort := os.Getenv("DB_PORT")

    if dbPort == "" {
        dbPort = "5432"
    }

    if _, err := strconv.Atoi(dbPort); err != nil {
        return nil, err
    }

    appPort := os.Getenv("APP_PORT")

    if appPort == "" {
        appPort = "8080"
    }

    return &Config{
        AppPort:    appPort,
        DBHost:     os.Getenv("DB_HOST"),
        DBPort:     dbPort,
        DBName:     os.Getenv("DB_NAME"),
        DBUser:     os.Getenv("DB_USER"),
        DBPassword: os.Getenv("DB_PASSWORD"),
    }, nil
}

func (c Config) DatabaseURL() string {
    u := url.URL{
        Scheme: "postgres",
        User:   url.UserPassword(c.DBUser, c.DBPassword),
        Host:   net.JoinHostPort(
            c.DBHost,
            fmt.Sprint(c.DBPort),
        ),
        Path: "/" + c.DBName,
    }

    query := u.Query()
    query.Set("sslmode", "disable")
    u.RawQuery = query.Encode()
    return u.String()

}