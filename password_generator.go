package main

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	lowercase = "abcdefghijklmnopqrstuvwxyz"
	uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits    = "0123456789"
	symbols   = "!@#$%^&*()_+-=[]{}|;:,.<>?"
)

func generatePassword(length int, useLower, useUpper, useDigits, useSymbols bool) (string, error) {
	var chars string

	if useLower {
		chars += lowercase
	}
	if useUpper {
		chars += uppercase
	}
	if useDigits {
		chars += digits
	}
	if useSymbols {
		chars += symbols
	}

	if chars == "" {
		return "", fmt.Errorf("no character sets selected")
	}

	if length <= 0 {
		return "", fmt.Errorf("password length must be positive")
	}

	password := make([]byte, length)
	charLen := len(chars)

	for i := 0; i < length; i++ {
		randomByte := make([]byte, 1)
		_, err := rand.Read(randomByte)
		if err != nil {
			return "", err
		}
		password[i] = chars[int(randomByte[0])%charLen]
	}

	return string(password), nil
}

func askYesNo(question string, defaultVal bool) bool {
	reader := bufio.NewReader(os.Stdin)
	defaultStr := "n"
	if defaultVal {
		defaultStr = "y"
	}
	fmt.Printf("%s [%s]: ", question, defaultStr)
	response, _ := reader.ReadString('\n')
	response = strings.ToLower(strings.TrimSpace(response))

	if response == "" {
		return defaultVal
	}
	return strings.HasPrefix(response, "y")
}

func askNumber(question string, defaultValue int) int {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s [%d]: ", question, defaultValue)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(response)

	if response == "" {
		return defaultValue
	}

	num, err := strconv.Atoi(response)
	if err != nil || num <= 0 {
		return defaultValue
	}
	return num
}

func main() {
	fmt.Println("=== Генератор паролей ===")
	fmt.Println()

	length := askNumber("Длина пароля?", 12)
	hasUpper := askYesNo("Добавить заглавные буквы?", true)
	hasLower := askYesNo("Добавить строчные буквы?", true)
	hasDigits := askYesNo("Добавить цифры?", true)
	hasSymbols := askYesNo("Добавить спецсимволы?", false)

	fmt.Println()
	password, err := generatePassword(length, hasLower, hasUpper, hasDigits, hasSymbols)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Пароль: %s\n", password)
	fmt.Println()

	filename := fmt.Sprintf("passwords_%d.txt", time.Now().Unix())
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Ошибка при создании файла: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	content := fmt.Sprintf("Пароль: %s\nДата: %s\nДлина: %d\n",
		password, time.Now().Format("02.01.2006 15:04:05"), length)

	_, err = file.WriteString(content)
	if err != nil {
		fmt.Printf("Ошибка при записи в файл: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Сохранён в файл: %s\n", filename)
}
