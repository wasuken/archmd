package main

import (
	"bufio"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed commonparts/*.md
var commonParts embed.FS

var commonName = regexp.MustCompile(`^[a-z0-9_-]+$`)

func commonPartNames(parts fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(parts, "commonparts")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			name := strings.TrimSuffix(entry.Name(), ".md")
			if commonName.MatchString(name) {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

// 全部品を検証・取得してから、呼び出し側で設定ファイルに触れる。
func composeCommon(parts fs.FS, names []string) (string, error) {
	available, err := commonPartNames(parts)
	if err != nil {
		return "", err
	}
	known := make(map[string]bool, len(available))
	for _, name := range available {
		known[name] = true
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if !commonName.MatchString(name) || seen[name] || !known[name] {
			return "", fmt.Errorf("common: 不正・重複・未登録の名前 %q。使える名前: %s", name, strings.Join(available, ", "))
		}
		seen[name] = true
	}
	var contents []string
	for _, name := range names {
		data, err := fs.ReadFile(parts, "commonparts/"+name+".md")
		if err != nil {
			return "", err
		}
		contents = append(contents, strings.Trim(string(data), "\r\n"))
	}
	return strings.Join(contents, "\n\n") + "\n", nil
}

func writeCommon(parts fs.FS, names []string, yes bool, in io.Reader, out, errOut io.Writer) error {
	if len(names) == 0 {
		available, err := commonPartNames(parts)
		if err != nil {
			return err
		}
		for _, name := range available {
			if _, err := fmt.Fprintln(out, name); err != nil {
				return err
			}
		}
		return nil
	}
	content, err := composeCommon(parts, names)
	if err != nil {
		return err
	}
	path, found, err := commonRulesLocation()
	if err != nil {
		return err
	}
	if found && !yes {
		if _, err := io.WriteString(errOut, "common.md が既にあります。置き換えますか? [y/N]"); err != nil {
			return err
		}
		answer, err := bufio.NewReader(in).ReadString('\n')
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		answer = strings.TrimSuffix(strings.TrimSuffix(answer, "\n"), "\r")
		if answer != "y" && answer != "Y" && answer != "yes" {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	// 同じディレクトリで作成し、完成したファイルだけをリネームで配置する。
	temp, err := os.CreateTemp(filepath.Dir(path), ".common-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := io.WriteString(temp, content); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
