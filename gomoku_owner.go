package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

const (
	gomokuForceEndGlobalText = "全局强制结束"
	gomokuForceEndGroupText  = "强制结束棋局"
)
const gomokuOwnerFile = "gomoku_owner.txt"
const gomokuOwnerIDMax = 128

var gomokuOwner = struct {
	sync.Mutex
	dir, id string
}{}

func gomokuValidOwnerID(id string) bool {
	if id == "" { return true }
	return len(id) <= gomokuOwnerIDMax && utf8.ValidString(id) && gomokuSafeFragment(id) && strings.IndexFunc(id, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) < 0
}

func gomokuLoadOwner(dir string) error {
	if dir == "" { return errors.New("owner settings directory unavailable") }
	gomokuOwner.Lock()
	defer gomokuOwner.Unlock()
	if gomokuOwner.dir == dir { return nil }
	// Even a damaged file can be repaired by saving from the local settings window.
	gomokuOwner.id, gomokuOwner.dir = "", dir
	f, err := os.Open(filepath.Join(dir, gomokuOwnerFile))
	if err == nil {
		defer f.Close()
		data, readErr := io.ReadAll(io.LimitReader(f, gomokuOwnerIDMax+2))
		if readErr != nil { return readErr }
		id := strings.TrimSuffix(string(data), "\n")
		if !gomokuValidOwnerID(id) { return errors.New("invalid owner settings") }
		gomokuOwner.id = id
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func gomokuOwnerSetting() string {
	gomokuOwner.Lock()
	defer gomokuOwner.Unlock()
	return gomokuOwner.id
}

func gomokuSaveOwner(value string) error {
	id := strings.TrimSpace(value)
	if !gomokuValidOwnerID(id) { return errors.New("请输入单个有效的主人 ID（不能包含空格），或留空后保存。") }
	gomokuOwner.Lock()
	defer gomokuOwner.Unlock()
	if gomokuOwner.dir == "" { return errors.New("无法读取主人配置，请检查插件数据目录及文件权限。") }
	if err := gomokuWriteOwner(gomokuOwner.dir, id); err != nil { return errors.New("主人 ID 保存失败，请检查插件数据目录的写入权限。") }
	gomokuOwner.id = id
	return nil
}

func gomokuWriteOwner(dir, id string) error {
	return gomokuWriteSetting(dir, gomokuOwnerFile, id)
}

func gomokuWriteSetting(dir, name, value string) error {
	if err := os.MkdirAll(dir, 0700); err != nil { return err }
	f, err := os.CreateTemp(dir, name+"-*.tmp")
	if err != nil { return err }
	defer os.Remove(f.Name())
	_, err = f.WriteString(value+"\n")
	if err == nil { err = f.Sync() }
	closeErr := f.Close()
	if err != nil { return err }
	if closeErr != nil { return closeErr }
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

func (e *gomokuEngine) forceEnd(robot, group, sender string, allGroups bool) string {
	command, scope := gomokuForceEndGroupText, "本群"
	if allGroups {
		command, scope = gomokuForceEndGlobalText, "所有群"
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	owner := gomokuOwnerSetting()
	if owner == "" {
		return "未设置主人 ID，「" + command + "」未启用。"
	}
	if owner != sender {
		return "只有在插件设置中配置的主人可以使用「" + command + "」。"
	}
	if e.rooms == nil {
		return "棋局插件尚未启用。"
	}
	if !e.purgeSavedTables(gomokuKey{robot:robot,group:group},allGroups) { return gomokuSaveErrorText }
	tables, requests := e.clearTablesLocked(robot, group, allGroups)
	if tables == 0 && requests == 0 {
		return "当前机器人在" + scope + "没有待选规格、报名中或进行中的棋桌。"
	}
	return fmt.Sprintf("已清理当前机器人在%s的 %d 桌及 %d 项待选规格，不判胜负、不结算。", scope, tables, requests)
}

// Caller holds e.mu. Preserve settled results and independent settings.
func (e *gomokuEngine) clearTablesLocked(robot, group string, allGroups bool) (tables, requests int) {
	matches := func(key gomokuKey) bool {
		return key.robot == robot && (allGroups || key.group == group)
	}
	for key := range e.specRequests {
		if matches(key) {
			delete(e.specRequests, key)
			requests++
		}
	}
	for key, room := range e.rooms {
		if !matches(key) || room.table == nil {
			continue
		}
		// Do not advance the table or call settle. Keep any earlier completed result.
		room.table.stopPendingPush()
		room.table = nil
		if room.latest.at.IsZero() {
			delete(e.rooms, key)
		}
		tables++
	}
	return tables, requests
}
