package main

import (
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "unicode"
 "unicode/utf8"
)

const gomokuDefaultTitle = "崇仁坊地下棋局"
const gomokuTitleFile = "gomoku_title.txt"
const gomokuTitleMax = 24

var gomokuTitleConfig struct {
 sync.RWMutex
 dir, value string
}

func gomokuValidTitle(value string) bool {
 return utf8.ValidString(value) && utf8.RuneCountInString(value) <= gomokuTitleMax &&
  !strings.Contains(value, BeeSeparator) && !strings.ContainsAny(value, "<>") &&
  strings.IndexFunc(value, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func gomokuLoadTitle(dir string) error {
 if dir == "" { return errors.New("title settings directory unavailable") }
 gomokuTitleConfig.Lock()
 defer gomokuTitleConfig.Unlock()
 if gomokuTitleConfig.dir == dir { return nil }
 gomokuTitleConfig.dir, gomokuTitleConfig.value = dir, ""
 f, err := os.Open(filepath.Join(dir, gomokuTitleFile))
 if errors.Is(err, os.ErrNotExist) { return nil }
 if err != nil { return err }
 defer f.Close()
 data, err := io.ReadAll(io.LimitReader(f, gomokuTitleMax*utf8.UTFMax+2))
 if err != nil { return err }
 value := strings.TrimSuffix(string(data), "\n")
 if !gomokuValidTitle(value) { return errors.New("invalid title settings") }
 gomokuTitleConfig.value = strings.TrimSpace(value)
 return nil
}

func gomokuTitle() string {
 gomokuTitleConfig.RLock()
 defer gomokuTitleConfig.RUnlock()
 if value := gomokuTitleConfig.value; value != "" { return value }
 return gomokuDefaultTitle
}

func gomokuSaveTitle(input string) error {
 value := strings.TrimSpace(input)
 if !gomokuValidTitle(value) { return errors.New("请输入不超过 24 个字符的单行标题，不含尖括号。") }
 gomokuTitleConfig.Lock()
 defer gomokuTitleConfig.Unlock()
 if gomokuTitleConfig.dir == "" { return errors.New("插件数据目录不可用，未保存棋局标题。") }
 if err := gomokuWriteSetting(gomokuTitleConfig.dir, gomokuTitleFile, value); err != nil {
  return errors.New("棋局标题保存失败，请检查插件数据目录的写入权限。")
 }
 gomokuTitleConfig.value = value
 return nil
}

var gomokuTitleEscape = strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "{", `\{`, "}", `\}`, "[", `\[`, "]", `\]`, "(", `\(`, ")", `\)`, "#", `\#`, "+", `\+`, "-", `\-`, ".", `\.`, "!", `\!`, "|", `\|`, "~", `\~`, "&", `\&`, "@", `\@`, "=", `\=`)
