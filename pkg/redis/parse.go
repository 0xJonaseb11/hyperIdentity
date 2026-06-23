package redis

import (
	"net/url"
	"strconv"
	"strings"
)

func ParseRedisURL(raw string) (Config, error) {
	if strings.HasPrefix(raw, "redis://") || strings.HasPrefix(raw, "rediss://") {
		u, err := url.Parse(raw)
		if err != nil {
			return Config{}, err
		}

		cfg := Config{Addr: u.Host, PoolSize: 10}
		if u.User != nil {
			if password, ok := u.User.Password(); ok {
				cfg.Password = password
			}
		}
		if u.Path != "" && u.Path != "/" {
			db, err := strconv.Atoi(strings.TrimPrefix(u.Path, "/"))
			if err == nil {
				cfg.DB = db
			}
		}
		return cfg, nil
	}

	return Config{Addr: raw, PoolSize: 10}, nil
}
