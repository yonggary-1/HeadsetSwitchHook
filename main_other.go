//go:build !windows

package main

import "fmt"

func main() { fmt.Println(AppName + " 은(는) Windows 전용 프로그램입니다.") }
