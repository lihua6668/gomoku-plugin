package main

import (
 "fmt"
 "strings"
)

const (
 marketName = "大富翁"
 marketStandardCommand = "普通大富翁"
 marketAdvancedName = "高级大富翁"
 marketManualChoice = "按钮不可用时，可手动发送「" + marketStandardCommand + "」或「" + marketAdvancedName + "」开桌。"
 marketCommonIntro = "两种玩法均可 2–4 人参加，沿用相同的排名结算。"
)

func marketModeName(advanced bool) string {
 if advanced {
  return marketAdvancedName
 }
 return marketName
}

func marketModeIntro(markdown bool) string {
 return fmt.Sprintf("%s每人起始 1,200 银两，买地后按固定租金收费，不盖房。\n%s每人起始 10,000 银两，停在自家地块自动缴费升一级，最高 %d 级，租金随等级提高。可抵押救急、拆房、成套经营、拍卖和玩家交易。",
  marketTileName(marketName, markdown)+" · ", marketTileName(marketAdvancedName, markdown)+" · ", marketMaxHouseLevel)
}

func marketSendMenu(bee *BeeAPI, group string) {
 button := func(label, command string) Button {
  return Button{Label: label, Data: command, Style: 1, Type: 2, Permission: 2, Enter: true, UnsupportTips: "请手动发送「"+command+"」"}
 }
 keyboard, err := BuildKeyboard("", [][]Button{{button(marketName, marketStandardCommand), button(marketAdvancedName, marketAdvancedName)}})
 if err != nil {
  gomoku.log("market_menu_keyboard_build_failed")
  keyboard = ""
 }
 brand := gomokuTitle()
 title := marketChess.titleWith(brand)
 markdownTitle := marketChess.titleWith(gomokuTitleEscape.Replace(brand))
 intro := marketModeIntro(true) + "\n" + marketCommonIntro
 send := func(keys string) (gomokuReceipt, string) {
  text := intro
  if keys == "" {
   text += "\n" + marketManualChoice
  }
  result, err := bee.SendGroupMarkdownEx(group, "## "+markdownTitle+"\n\n"+strings.ReplaceAll(text, "\n", "\n\n"), keys, false)
  return gomokuInterpretReceipt(result, err), result
 }
 status, result := send(keyboard)
 if status == gomokuRejectedFormat && keyboard != "" && !gomokuMarkdownUnavailable(result) {
  status, _ = send("")
 }
 if status == gomokuRejectedFormat {
  gomokuSendPlain(bee, group, title+"\n"+marketModeIntro(false)+"\n"+marketCommonIntro+"\n"+marketManualChoice, "", marketChess)
 } else if status == gomokuUnconfirmed {
  gomoku.log("market_menu_delivery_unconfirmed_no_retry")
 }
}
