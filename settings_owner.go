//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	settingsOwnerEditID = 101
	settingsOwnerSaveID = 102
	settingsOwnerFeedbackID = 103
	settingsWMCommand = 0x0111
	settingsOwnerHint = "填服务器显示的群消息发送者 ID；「" + gomokuForceEndGlobalText + "」清所有群，「" + gomokuForceEndGroupText + "」只清本群。留空保存可禁用。"
)

var (
	settingsGetDlgItem = user32.NewProc("GetDlgItem")
	settingsSendMessage = user32.NewProc("SendMessageW")
	settingsGetWindowText = user32.NewProc("GetWindowTextW")
	settingsSetWindowText = user32.NewProc("SetWindowTextW")
	settingsGetStockObject = gdi32.NewProc("GetStockObject")
)

func settingsControls(hwnd, instance uintptr, dpi int) {
	add := func(class, text string, exStyle, style uintptr, x, y, width, height int, id uintptr) uintptr {
		className, _ := syscall.UTF16PtrFromString(class)
		label, _ := syscall.UTF16PtrFromString(text)
		control, _, _ := procCreateWindowExW.Call(exStyle, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(label)), 0x50000000|style,
			uintptr(scaleDPI(x,dpi)), uintptr(scaleDPI(y,dpi)), uintptr(scaleDPI(width,dpi)), uintptr(scaleDPI(height,dpi)), hwnd, id, instance, 0)
		if control != 0 {
			font, _, _ := settingsGetStockObject.Call(17) // DEFAULT_GUI_FONT
			settingsSendMessage.Call(control, 0x0030, font, 1) // WM_SETFONT
		}
		return control
	}
	add("STATIC", "主人 ID", 0, 0x0200, 46, 142, 75, 28, 104) // SS_CENTERIMAGE
	edit := add("EDIT", gomokuOwnerSetting(), 0x200, 0x10080, 124, 142, 354, 28, settingsOwnerEditID)
	if edit != 0 {
		settingsSendMessage.Call(edit, 0x00c5, 256, 0) // EM_SETLIMITTEXT
		add("BUTTON", "保存", 0, 0x10000, 490, 142, 103, 28, settingsOwnerSaveID)
	}
	add("STATIC", settingsOwnerHint, 0, 0, 46, 178, 547, 34, settingsOwnerFeedbackID)
	add("STATIC", "棋局标题", 0, 0x0200, 46, 216, 75, 28, 114)
	edit = add("EDIT", gomokuTitle(), 0x200, 0x10080, 124, 216, 354, 28, 111)
	if edit != 0 {
		settingsSendMessage.Call(edit, 0x00c5, 256, 0)
		add("BUTTON", "保存标题", 0, 0x10000, 490, 216, 103, 28, settingsTitleSaveID)
	}
	add("STATIC", settingsTitleHint, 0, 0, 46, 252, 547, 34, 113)
	add("STATIC", "超管 ID", 0, 0x0200, 46, 284, 75, 28, 124)
	edit = add("EDIT", planeSuperAdmin(), 0x200, 0x10080, 124, 284, 354, 28, 121)
	if edit != 0 {
		settingsSendMessage.Call(edit, 0x00c5, 256, 0)
		add("BUTTON", "保存超管", 0, 0x10000, 490, 284, 103, 28, 122)
	}
	add("STATIC", "飞机头比赛超级管理员；主人自带超管权限。留空保存可清除。", 0, 0, 46, 320, 547, 34, 123)
}

func settingsPlaneAdminSave(hwnd uintptr) {
 edit,_,_:=settingsGetDlgItem.Call(hwnd,121)
 if edit==0{return}
 var value [257]uint16
 settingsGetWindowText.Call(edit,uintptr(unsafe.Pointer(&value[0])),uintptr(len(value)))
 text:="超管 ID 已保存，即时生效。主人仍拥有超管权限。"
 if err:=planeSaveAdmin(syscall.UTF16ToString(value[:]));err!=nil {text=err.Error()}
 feedback,_,_:=settingsGetDlgItem.Call(hwnd,123)
 p,_:=syscall.UTF16PtrFromString(text)
 settingsSetWindowText.Call(feedback,uintptr(unsafe.Pointer(p)))
}

const settingsTitleSaveID = 112
const settingsTitleHint = "最多 24 个字符；保存后立即生效，留空保存恢复默认。"
var settingsInvalidateRect = user32.NewProc("InvalidateRect")

func settingsTitleSave(hwnd uintptr) {
	edit, _, _ := settingsGetDlgItem.Call(hwnd, 111)
	if edit == 0 { return }
	var value [257]uint16
	settingsGetWindowText.Call(edit, uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)))
	text := "棋局标题已保存。" + settingsTitleHint
	if err := gomokuSaveTitle(syscall.UTF16ToString(value[:])); err != nil {
		text = err.Error()
	} else {
		caption, _ := syscall.UTF16PtrFromString(gomokuTitle() + " 设置")
		settingsSetWindowText.Call(hwnd, uintptr(unsafe.Pointer(caption)))
		saved, _ := syscall.UTF16PtrFromString(gomokuTitle())
		settingsSetWindowText.Call(edit, uintptr(unsafe.Pointer(saved)))
		settingsInvalidateRect.Call(hwnd, 0, 0)
	}
	feedback, _, _ := settingsGetDlgItem.Call(hwnd, 113)
	body, _ := syscall.UTF16PtrFromString(text)
	settingsSetWindowText.Call(feedback, uintptr(unsafe.Pointer(body)))
}

func settingsOwnerSave(hwnd uintptr) {
	edit, _, _ := settingsGetDlgItem.Call(hwnd, settingsOwnerEditID)
	if edit == 0 { return }
	var value [257]uint16
	settingsGetWindowText.Call(edit, uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)))
	text := "主人 ID 已保存，即时生效。" + settingsOwnerHint
	if err := gomokuSaveOwner(syscall.UTF16ToString(value[:])); err != nil {
		text = err.Error()
	} else {
		id := gomokuOwnerSetting()
		saved, _ := syscall.UTF16PtrFromString(id)
		settingsSetWindowText.Call(edit, uintptr(unsafe.Pointer(saved)))
		if id == "" { text = "主人 ID 已清空，强制结束指令已禁用。" }
	}
	feedback, _, _ := settingsGetDlgItem.Call(hwnd, settingsOwnerFeedbackID)
	body, _ := syscall.UTF16PtrFromString(text)
	settingsSetWindowText.Call(feedback, uintptr(unsafe.Pointer(body)))
}
