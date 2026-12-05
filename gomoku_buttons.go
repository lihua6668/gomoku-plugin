package main

func gomokuKeyboard(n gomokuNotice) string {
	w := n.game.words()
	cmd := func(label, data string, enter bool, only ...string) Button {
		b := Button{Label:label, Data:n.lobbyCommand(data), Style:1, Type:2, Permission:2, Enter:enter, UnsupportTips:"请手动发送「"+data+"」"}
		if len(only) > 0 && only[0] != "" { b.Permission, b.UserIDs = 0, only }
		return b
	}
 if n.signupReminder {
  var row []Button
  if n.signupCanJoin { row=append(row,cmd("报名",w.join,true)) }
  if n.signupStart!="" {
   host:=n.players[1]; if n.game==planeMatchChess { host=n.matchHost }
   row=append(row,cmd(n.signupStart,n.signupStart,true,host))
  }
  if len(row)==0{return ""}
  out,_:=BuildKeyboard("",[][]Button{row});return out
 }
 if a:=planeMatchActionsIf(n);len(a)>0 {
  rows:=planeActionRows(a, "")
  for i:=range rows {for j:=range rows[i]{b:=&rows[i][j];if n.matchHost!=""&&b.Data!=w.join&&b.Data!=w.view{b.Permission=0;b.UserIDs=[]string{n.matchHost}};b.Data=n.lobbyCommand(b.Data)}}
  out,_:=BuildKeyboard("",rows);return out
 }
	if n.game == numberBomb {
		if rows := bombButtonRows(n, cmd); len(rows) != 0 {
			out, err := BuildKeyboard("", rows)
			if err != nil { gomoku.log("keyboard_build_failed") }
			return out
		}
	}
	var row []Button
	switch n.stage {
	case gomokuChoosingSpec:
		if n.game == mineChess && n.mine.mode == mineNoMode {
			for _, mode := range mineModes { row = append(row, cmd(mode.label(), mode.command(), true, n.players[gomokuBlack])) }
		} else {
			for _, spec := range boardSpecs { row = append(row, cmd(spec.label(n.game), spec.command(n.game), true, n.players[gomokuBlack])) }
		}
		if n.game == mineChess { row = append(row, cmd("取消选局", w.cancel, true, n.players[gomokuBlack])) }
	case gomokuWaiting:
		row = []Button{cmd(w.join, w.join, true), cmd("取消报名", w.cancel, true, n.players[gomokuBlack])}
	case gomokuPlaying:
		row = []Button{cmd("输入坐标", w.play+" ", false, n.players[n.next]), cmd(w.view, w.view, true), cmd("认输", w.resign, true, n.players[gomokuBlack], n.players[gomokuWhite])}
	case gomokuFinished:
		row = []Button{cmd("再开一桌", w.create, true), cmd(w.view, w.view, true)}
	case gomokuOccupied:
		row = []Button{cmd(w.view, w.view, true)}
	default:
		row = []Button{cmd("开一桌", w.create, true), cmd(w.view, w.view, true), cmd("帮助", w.help, true)}
	}
	rows := [][]Button{row}
	if n.game == mineChess && n.stage == gomokuWaiting { rows[0] = []Button{cmd("挑战",w.join,true),cmd("取消报名",w.cancel,true,n.players[gomokuBlack])} }
	if n.game == planeChess {
		if n.stage == gomokuWaiting { rows[0] = []Button{cmd("挑战",w.join,true),cmd("取消报名",w.cancel,true,n.players[gomokuBlack])} }
		if n.stage == gomokuDeploy { rows[0] = []Button{cmd("查看布阵进度",w.view,true),cmd("取消布阵",w.cancel,true,n.players[gomokuBlack])} }
	}
	if isPlaneGame(n.game) && n.stage == gomokuPlaying { rows = append(rows, []Button{cmd(planeModelText, planeModelText, true)}) }
	if n.game == drinkChallenge {
		switch n.stage {
		case gomokuWaiting:
			rows[0] = []Button{cmd("挑战", w.join, true), cmd("撤席", w.cancel, true, n.players[gomokuBlack])}
		case gomokuPlaying:
			rows[0] = []Button{cmd(w.play, w.play, true, n.players[n.next]), cmd(w.view, w.view, true)}
		}
	}
	if n.game == weiqiChess && n.stage == gomokuPlaying {
		players := n.players[1:3]
		if n.weiqi.scoring {
			rows = [][]Button{{cmd("标记死子",weiqiMarkText+" ",false,players...),cmd("确认结果",weiqiConfirmText,true,players...),cmd("恢复对弈",weiqiResumeText,true,players...)},{cmd(w.view,w.view,true),cmd("认输",w.resign,true,players...)}}
		} else if n.text != "计时提醒。" {
			rows = append(rows,[]Button{cmd("停一手",weiqiPassText,true,n.players[n.next])})
		}
	}
	if n.game == militaryChess && n.stage == gomokuPlaying { rows = append(rows, []Button{cmd("翻棋", "翻 ", false, n.players[n.next])}) }
	if n.game == flightChess {
		switch n.stage {
		case gomokuWaiting:
			if n.flight.count >= 2 { rows[0] = append(row, cmd("开始飞行棋", flightStartText, true, n.players[1])) }
		case gomokuPlaying:
			row = []Button{cmd(w.view,w.view,true), cmd(flightResumeText,flightResumeText,true)}
			if !n.flight.auto[n.next] {
				if n.flight.dice == 0 { row = append([]Button{cmd(flightRollText,flightRollText,true,n.players[n.next])},row...) } else {
					var moves []Button
					for _, i := range n.flight.choices(n.next) { s := "飞 " + string(rune('1'+i)); moves = append(moves,cmd(s,s,true,n.players[n.next])) }
					rows = append(rows[:1], moves)
				}
			}
			rows[0] = row
		}
	}
	if n.game == marketChess {
		switch n.stage {
		case gomokuWaiting:
			rows[0] = []Button{cmd("加入",w.join,true),cmd("取消报名",w.cancel,true,n.players[gomokuBlack])}
			if n.market.count >= 2 { rows[0] = append(rows[0],cmd("开始",marketStartText,true,n.players[gomokuBlack])) }
		case gomokuFinished, gomokuNeutral:
			rows[0][0] = cmd("选择玩法", marketName, true)
		case gomokuPlaying:
			b:=&n.market
			rows[0] = []Button{cmd(w.view,w.view,true)}
			if b.phase==marketFree {rows[0]=append(rows[0],cmd("接管",marketResumeText,true))}
			var actions []Button
			users:=[]string{n.players[n.next]}
			if b.phase==marketAuction {
				users=nil
				for s:=gomokuBlack;int(s)<=b.count;s++ {if s!=n.next && b.player[s].out==0 {users=append(users,n.players[s])}}
			}
			for _, a := range marketTurnActions(n) {actions=append(actions,cmd(a.label,a.command,!a.fill,users...))}
			if len(actions)>0 {rows=append([][]Button{actions},rows...)}
			if props:=marketPropertyActions(n);len(props)>0 {
				var propertyRow []Button
				for _,a:=range props {propertyRow=append(propertyRow,cmd(a.label,a.command,false,n.players[n.next]))}
				rows=append(rows,propertyRow)
			}
			if q:=b.trade;q.buyer!=0 {
				rows=append(rows,[]Button{cmd("接受报价",marketAcceptText+" "+q.token,true,n.players[q.buyer]),cmd("拒绝报价",marketRejectText+" "+q.token,true,n.players[q.buyer])})
			}
		}
	}
	k, err := BuildKeyboard("", rows)
	if err != nil { gomoku.log("keyboard_build_failed"); return "" }
	return k
}

func gomokuInline(bee *BeeAPI, label, data string, input bool) string {
	var s string
	var err error
	if input { s, err = bee.InlineCommandInputText(label, data) } else { s, err = bee.InlineCommand(label, data) }
	if err == nil && gomokuSafeFragment(s) { return s }
	return "「" + label + "」"
}

func gomokuLobbyCmdLine(bee *BeeAPI,n gomokuNotice) string {
 if actions:=planeMatchActionsIf(n);len(actions)>0 {
  for i:=range actions {actions[i].data=n.lobbyCommand(actions[i].data)}
  return planeActionLine(bee,actions)
 }
 if n.stage==gomokuChoosingSpec {
  if n.game==mineChess && n.mine.mode==mineNoMode {
   return gomokuInline(bee,mineDual.label(),n.lobbyCommand(mineDual.command()),false)+"　"+gomokuInline(bee,minePoints.label(),n.lobbyCommand(minePoints.command()),false)
  }
  if n.game!=planeChess && n.game!=mineChess {return ""}
  var line string
  for _, spec:=range boardSpecs {
   if line!="" {line+="　"}
   line+=gomokuInline(bee,spec.label(n.game),n.lobbyCommand(spec.command(n.game)),false)
  }
  return line
 }
 w:=n.game.words()
 label:=w.join
 if n.game==mineChess || n.game==planeChess || n.game==drinkChallenge {label="挑战"}
 if n.game==marketChess {label="加入"}
 line:=gomokuInline(bee,label,n.lobbyCommand(w.join),false)
 if n.game==flightChess && n.flight.count>=2 {line+="　"+gomokuInline(bee,flightStartText,n.lobbyCommand(flightStartText),false)}
 if n.game==marketChess && n.market.count>=2 {line+="　"+gomokuInline(bee,"开始",n.lobbyCommand(marketStartText),false)}
 return line
}

func gomokuCmdLine(bee *BeeAPI, n gomokuNotice) string {
	if n.game == numberBomb {
		if line := bombCmdLine(bee,n); line != "" { return line }
	}
	w := n.game.words()
	if n.stage==gomokuChoosingSpec || n.stage==gomokuWaiting { return gomokuLobbyCmdLine(bee,n) }
	if a:=planeMatchActionsIf(n);len(a)>0{return planeActionLine(bee,a)}
	if n.game == planeChess && n.stage == gomokuDeploy { return gomokuInline(bee,"查看布阵进度",w.view,false) }
	if n.game == drinkChallenge && n.stage == gomokuPlaying {
		return gomokuInline(bee, w.play, w.play, false) + "　" + gomokuInline(bee, w.view, w.view, false)
	}
	if n.game == marketChess && n.stage == gomokuPlaying {
		var line string
		// On servers without buttons, the advanced operations still have explicit
		// manual instructions; avoid one SDK call per asset operation.
		if n.market.phase==marketFree {
			for _, a := range marketTurnActions(n) { line += gomokuInline(bee,a.label,a.command,a.fill) + "　" }
			if n.market.player[n.next].auto { line += gomokuInline(bee,"接管",marketResumeText,false) + "　" }
		}
		return line + gomokuInline(bee,w.view,w.view,false)
	}
	if n.game == flightChess && n.stage == gomokuPlaying {
		line := gomokuInline(bee,w.view,w.view,false)
		if n.flight.auto[n.next] { return gomokuInline(bee,flightResumeText,flightResumeText,false)+"　"+line }
		if n.flight.dice == 0 { return gomokuInline(bee,flightRollText,flightRollText,false)+"　"+line }
		return gomokuInline(bee,"选择飞机","飞 ",true)+"　"+line
	}
	if n.game == weiqiChess && n.stage == gomokuPlaying {
		if n.weiqi.scoring {
			return gomokuInline(bee,"标记死子",weiqiMarkText+" ",true)+"　"+gomokuInline(bee,"确认结果",weiqiConfirmText,false)+"　"+gomokuInline(bee,"恢复对弈",weiqiResumeText,false)+"　"+gomokuInline(bee,w.view,w.view,false)
		}
		return gomokuInline(bee,"输入落子坐标",w.play+" ",true)+"　"+gomokuInline(bee,"停一手",weiqiPassText,false)+"　"+gomokuInline(bee,w.view,w.view,false)
	}
	if n.game == militaryChess && n.stage == gomokuPlaying {
		return gomokuInline(bee,"翻棋","翻 ",true)+"　"+gomokuInline(bee,"走棋","走 ",true)+"　"+gomokuInline(bee,w.view,w.view,false)
	}
	switch n.stage {
	case gomokuPlaying:
		return gomokuInline(bee, "输入"+w.moveName+"坐标", w.play+" ", true) + "　" + gomokuInline(bee, w.view, w.view, false)
	case gomokuFinished:
		if n.game == marketChess { return gomokuInline(bee, "选择玩法", marketName, false) }
		return gomokuInline(bee, "再开一桌", w.create, false)
	case gomokuOccupied:
		return gomokuInline(bee, w.view, w.view, false)
	default:
		return gomokuInline(bee, w.help, w.help, false)
	}
}
