package main

import (
	"flag"
	"time"
)

type Config struct {
	Addr           string
	DataDir        string
	SettingTimeout time.Duration
	AckTimeout     time.Duration
	ThrowDelay     time.Duration
	ConfirmTimeout time.Duration
	PollInterval   time.Duration
	RefreshEvery   time.Duration
	RotateEvery    time.Duration
}

func LoadConfig() Config {
	addr := flag.String("addr", "127.0.0.1:8090", "")
	dir := flag.String("dir", "./data", "")
	setting := flag.Duration("setting-timeout", 8*time.Second, "")
	ack := flag.Duration("ack-timeout", 2*time.Second, "")
	throw := flag.Duration("throw-delay", 10*time.Millisecond, "")
	confirm := flag.Duration("confirm-timeout", 3*time.Second, "")
	poll := flag.Duration("poll-interval", 5*time.Millisecond, "")
	refresh := flag.Duration("refresh-every", 30*time.Second, "")
	rotate := flag.Duration("rotate-every", 6*time.Hour, "")
	flag.Parse()
	return Config{
		Addr:           *addr,
		DataDir:        *dir,
		SettingTimeout: *setting,
		AckTimeout:     *ack,
		ThrowDelay:     *throw,
		ConfirmTimeout: *confirm,
		PollInterval:   *poll,
		RefreshEvery:   *refresh,
		RotateEvery:    *rotate,
	}
}
