package main

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// checkTrial 在 main 入口调用：若设置了试用期且已过期则返回 false（程序将静默退出）。
func checkTrial() bool {
	days, err := strconv.Atoi(TrialDaysStr)
	if err != nil || days <= 0 {
		return true
	}
	path, err := trialStatePath()
	if err != nil {
		return true
	}
	now := time.Now().Unix()
	firstUse := now
	if data, err := os.ReadFile(path); err == nil {
		if ts, err := strconv.ParseInt(string(data), 10, 64); err == nil {
			firstUse = ts
		}
	} else {
		dir := filepath.Dir(path)
		_ = os.MkdirAll(dir, 0700)
		_ = os.WriteFile(path, []byte(strconv.FormatInt(now, 10)), 0600)
	}
	elapsed := time.Duration(now-firstUse) * time.Second
	if elapsed >= time.Duration(days)*24*time.Hour {
		return false
	}
	return true
}

func trialStatePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "xc", "s"), nil
}
