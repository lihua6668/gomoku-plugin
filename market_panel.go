package main

import (
 "bytes"
 _ "embed"
 "fmt"
 "image"
 "image/jpeg"
 "strings"
 "sync"
 "time"

 "github.com/fogleman/gg"
 "golang.org/x/image/draw"
 "golang.org/x/image/font"
 "golang.org/x/image/font/basicfont"
)

const (
 marketStartText = "开始大富翁"
 marketRollText = "大富翁掷骰"
 marketBuyText = "大富翁买地"
 marketSkipText = "大富翁跳过"
 marketResumeText = "接管大富翁"
 marketImageSize = 1260
 marketTileSpacing = 154
)

var marketPayout = fmt.Sprintf("第一名 %s zxb，四人局第二名 %s zxb，其余各 %s zxb", gomokuSignedZXB(marketFirstZXB), gomokuSignedZXB(marketSecondZXB), gomokuSignedZXB(marketOtherZXB))

var marketWords = chessWords{create:marketName,join:"加入大富翁",play:marketRollText,view:"查看大富翁",cancel:"取消大富翁",help:"大富翁帮助",moveName:"行动"}
var marketOps = [...]struct{ kind gomokuCommandKind; text string }{{marketStart,marketStartText},{marketRoll,marketRollText},{marketBuy,marketBuyText},{marketSkip,marketSkipText},{marketResume,marketResumeText}}

func marketAction(s string) gomokuCommand {
 for _, op:= range marketOps {if s==op.text {return gomokuCommand{kind:op.kind,game:marketChess}}}
 return gomokuCommand{}
}

type marketPanelAction struct { label, command string; fill bool }

func marketTurnActions(n gomokuNotice) []marketPanelAction {
 b:=&n.market
 switch b.phase {
 case marketRentRescue: return []marketPanelAction{{"抵押救急",marketMortgageText+" ",true}}
 case marketAuction: return []marketPanelAction{{"参加竞拍",fmt.Sprintf("%s %d",marketBidText,b.nextBid(n.next)),true}}
 }
 if b.player[n.next].auto {return nil}
 if b.offer {
  skip:="跳过";if b.housesEnabled {skip="跳过并拍卖"}
  return []marketPanelAction{{"买地",marketBuyText,false},{skip,marketSkipText,false}}
 }
 return []marketPanelAction{{"掷骰",marketRollText,false}}
}

func marketPropertyActions(n gomokuNotice) (actions []marketPanelAction) {
 b:=&n.market
 if !b.housesEnabled || b.phase!=marketFree || b.offer || b.player[n.next].auto {return nil}
 var own,pledged,built,free bool
 for i,s:=range b.owner {
  if s!=n.next {continue}
  if b.mortgage[i]!=0 {pledged=true;continue}
  if b.trade.buyer!=0 && b.trade.pos==i {continue}
  own=true
  built=built || b.houseLevel[i]!=0
  free=free || b.trade.buyer==0
 }
 if own {actions=append(actions,marketPanelAction{"抵押",marketMortgageText+" ",true})}
 if pledged {actions=append(actions,marketPanelAction{"赎回",marketRedeemText+" ",true})}
 if built {actions=append(actions,marketPanelAction{"拆房",marketDemolishText+" ",true})}
 if free {actions=append(actions,marketPanelAction{"出售",marketSellText+" ",true})}
 return
}

var marketColors = [...]string{"","朱红","金黄","靛蓝","青绿"}
func marketBadgeText(s gomokuStone) string { return fmt.Sprintf("%d号·%s",s,marketColors[s]) }
func marketSide(s gomokuStone) string { return "【"+marketBadgeText(s)+"】" }

func marketTileName(name string, markdown bool) string {
 if markdown {return "**"+name+"**"}
 return name
}

// Expand the engine's stable player labels at render time without adding any mentions.
func marketSummary(n gomokuNotice,text string,markdown bool) string {
 if !markdown {return text}
 pairs:=make([]string,0,2*(n.market.count+len(marketTiles)))
 for s:=gomokuBlack;int(s)<=n.market.count;s++ {
  label:=marketSide(s)
  if avatar:=n.avatars[s];avatar!="" {pairs=append(pairs,label,"![#24px #24px]("+avatar+") "+label)}
 }
 seen:=make(map[string]bool,len(marketTiles))
 for _,tile:=range marketTiles {
  if seen[tile.name] {continue};seen[tile.name]=true
  pairs=append(pairs,"「"+tile.name+"」","「"+marketTileName(tile.name,true)+"」")
 }
 pairs=append(pairs,"经坊门领","经"+marketTileName("坊门",true)+"领","坊门已开",marketTileName("坊门",true)+"已开")
 return strings.NewReplacer(pairs...).Replace(text)
}

func marketBadgeLabel(n gomokuNotice,s gomokuStone, markdown bool) string {
 if b:=n.marketBadges[s];markdown && b.url!="" && time.Now().Before(b.refresh) { return fmt.Sprintf("![#%dpx #%dpx](%s)",marketBadgeWidth,marketBadgeHeight,b.url) }
 return marketSide(s)
}

func marketPlayerLabel(n gomokuNotice,s gomokuStone, mention func(gomokuStone)string, ping, markdown bool) string {
 label:=marketBadgeLabel(n,s,markdown)
 if ping {
  if tag:=mention(s);tag!="" {label+=" "+tag}
 } else if markdown && n.avatars[s]!="" {
  label+=" ![#24px #24px]("+n.avatars[s]+")"
 }
 return label
}

func marketPlayerDetails(n gomokuNotice,s gomokuStone, markdown bool) string {
 b:=n.market
 p:=b.player[s]
 total,plots:=b.assets(s)
 position:=marketTiles[p.pos].name
 if b.round == 0 {
  p.cash = b.initialCash()
  total = p.cash
 }
 if p.out!=0 {position="已破产"}
 items:=[]string{"位置："+position,fmt.Sprintf("现金：%d 银两",p.cash),fmt.Sprintf("总资产：%d 银两",total)}
 if plots>0 {items=append(items,fmt.Sprintf("地块：%d 块",plots))}
 if p.rank>0 {items=append(items,"结算："+gomokuSignedZXB(b.payouts()[s])+" zxb")}
 if markdown {
  for i, item:=range items {items[i]="`"+item+"`"}
  if p.out==0 {items[0]="`位置：` "+marketTileName(position,true)}
 }
 return strings.Join(items,"　")
}

func marketHelp(f func(string,bool)string) string {
 cmd:=func(s string)string{return f(s,false)}
 return "群内发 "+cmd(marketName)+" 打开玩法菜单，也可发 "+cmd(marketStandardCommand)+" 或 "+cmd(marketAdvancedName)+" 直接开桌。\n"+
 marketModeIntro(false)+"\n"+
 "两种玩法共用一桌和操作指令。点加入或发 "+cmd(marketWords.join)+" 报名，满 4 人自动开局。2–3 人由房主发 "+cmd(marketStartText)+" 开局。报名限 3 分钟，房主可用 "+cmd(marketWords.cancel)+"。\n"+
 fmt.Sprintf("坊市环线共 %d 格。", len(marketTiles))+"按报名顺序发 "+cmd(marketRollText)+fmt.Sprintf(" 走 1–6 格，经过或落在坊门领 %d 银两。\n", marketLapCash)+
 "遇可负担的无主地可发 "+cmd(marketBuyText)+" 或 "+cmd(marketSkipText)+"。高级大富翁买下地块时是 0 级，升级费为地价乘以目标等级，现金不足或满级时跳过。访客租金为基础租金乘以（房屋等级 + 1）。\n"+
 "普通局付不起租直接破产；高级局可抵押救急。破产时余钱给地主、自家地块恢复无主。现金最低为 0。\n"+
 "【高级局 · 地产经营】掷骰前可「大富翁抵押 06」「大富翁赎回 06」「大富翁拆房 06」。抵押连地带房按估值半价借银两，停租停升级；原价赎回。拆最高一级，退该级实付建造费的一半。按 01–07、08–14、15–21、22–28 分区，买齐一组可购地且都未抵押，区内盖房八折，租金不叠加。\n"+
 "【抵押救急】付不起租且有地可押，另给 60 秒；可连押几块，凑够自动付租。不续时，不代押，可发「大富翁放弃救急」。\n"+
 "【拍卖与交易】不买或买不起无主地，由其他未破产玩家竞拍 30 秒。半价起拍，每次至少加 50，发「大富翁出价 金额」。托管跳过不拍卖。掷骰前可发「大富翁出售 06 2 800」（地块号、买家号、报价），底价为地与现存房屋估值的一半。买家在 30 秒内发「大富翁接受」或「大富翁拒绝」，卖家掷骰或回合结束即撤销。\n"+
 "平时每回合 100 秒，购地及资产操作不续时；剩 60、40、20 秒尝试提醒。超时托管会掷骰、跳过购地，仍可自动盖房。用 "+cmd(marketResumeText)+" 恢复手动，用 "+cmd(marketWords.view)+" 查看。\n"+
 "仅剩一人或完成 20 轮结算。未破产者按现金及地产净值排名，高级局地价加已付盖房费、扣未还抵押款。同分比现金，再同分按报名顺序。破产者越晚出局名次越高。\n"+marketPayout+"。\n"+gomokuStatsHelp(f)
}

func marketFormat(n gomokuNotice,text string,mention func(gomokuStone)string,markdown bool) string {
 b:=n.market
 if (n.stage!=gomokuWaiting && n.stage!=gomokuPlaying && n.stage!=gomokuFinished) || b.count==0 {return text}
 var out strings.Builder
 out.WriteString(marketSummary(n,text,markdown))
 target:=n.next
 if n.stage==gomokuWaiting {
  target=gomokuBlack
  fmt.Fprintf(&out,"\n已报名 %d／4 人 · %d 格坊市。满 4 人自动开局；2–3 人时房主可发「%s」。",b.count,len(marketTiles),marketStartText)
 }
 if n.stage==gomokuPlaying {
  fmt.Fprintf(&out,"\n第 %d／%d 轮",b.round,marketRounds)
  if b.dice!=0 {fmt.Fprintf(&out," · 最近骰点 %d",b.dice)}
  switch {
  case b.phase==marketRentRescue:
   p:=b.player[target]
   fmt.Fprintf(&out,"\n应付租 %d 银两，还差 %d。可抵押：",b.pendingRent,b.pendingRent-p.cash)
   sep:=""
   for i:=range b.owner {if b.canMortgage(target,i) {fmt.Fprintf(&out,"%s%02d号 +%d",sep,i+1,b.plotValue(i)/2);sep="、"}}
   fmt.Fprint(&out,"。\n发送「大富翁抵押 地块号」或「大富翁放弃救急」。")
  case b.phase==marketAuction:
   fmt.Fprintf(&out,"\n正在拍卖%s。",marketPlotLabel(b.player[target].pos))
   if b.bidder!=0 {fmt.Fprintf(&out,"当前最高价：%s %d 银两。",marketSide(b.bidder),b.bid)}
   fmt.Fprintf(&out,"\n其他未出局玩家可发「%s %d」，最低出价 %d 银两。",marketBidText,b.nextBid(target),b.nextBid(target))
  case b.player[target].auto:out.WriteString("\n当前玩家托管中，可发送「接管大富翁」。")
  case b.offer:
   c:=marketTiles[b.player[target].pos]
   price:=fmt.Sprintf("地价：%d 银两",c.cost)
   rent:=fmt.Sprintf("租金：%d 银两",c.rent)
   if markdown {price="`"+price+"`";rent="`"+rent+"`"}
   fmt.Fprintf(&out,"\n「%s」%s　%s\n请选择买地或跳过。",marketTileName(c.name,markdown),price,rent)
   if b.housesEnabled {out.WriteString("主动跳过将由其他玩家竞拍。")}
  default:
   if !b.housesEnabled {out.WriteString("\n请当前玩家掷骰。") } else {
    out.WriteString("\n请当前玩家发送「大富翁掷骰」。")
    if b.trade.buyer==0 {out.WriteString("地产操作请按棋盘编号填写；发送「大富翁帮助」查看格式。")}
   }
  }
  if q:=b.trade;q.buyer!=0 {
   secs:=max(0,(time.Until(q.until)+time.Second-1)/time.Second)
   buyer:=mention(q.buyer)
   if buyer=="" {buyer=marketSide(q.buyer)}
   fmt.Fprintf(&out,"\n报价给%s：%s，%d 银两，剩 %d 秒。买家可发「%s」或「%s」。",buyer,marketPlotLabel(q.pos),q.price,secs,marketAcceptText,marketRejectText)
  }
 }
 order:=[4]gomokuStone{1,2,3,4}
 if n.stage==gomokuFinished && n.winner!=0 {
  for i:=1;i<=b.count;i++ {order[b.player[i].rank-1]=gomokuStone(i)}
 } else if n.stage==gomokuPlaying && target>1 {
  copy(order[1:target],order[:target-1]);order[0]=target
 }
 for _,s:=range order[:b.count] {
  p:=b.player[s]
  fmt.Fprintf(&out,"\n%s",marketPlayerLabel(n,s,mention,(!n.marketQuietRoster || s==target) && s!=b.trade.buyer,markdown))
  switch {
  case p.rank>0:fmt.Fprintf(&out," · 第 %d 名",p.rank)
  case n.stage==gomokuWaiting && s==gomokuBlack:out.WriteString(" · 房主")
  case n.stage==gomokuPlaying && s==target:out.WriteString(" · 当前行动")
  }
  if p.auto && n.stage==gomokuPlaying {out.WriteString(" · 托管")}
  fmt.Fprintf(&out,"\n%s",marketPlayerDetails(n,s,markdown))
 }
 if n.stage==gomokuWaiting {
  q:="";if markdown {q="> "}
  fmt.Fprintf(&out,"\n%s%s",q,marketPayout)
 }
 return out.String()
}

//go:embed assets/80936084-4e91-4283-88fd-4c35a4db133f/resource.jpeg
var marketArt []byte

var marketBackdrop = sync.OnceValue(func() image.Image {
 src,err:=jpeg.Decode(bytes.NewReader(marketArt))
 if err!=nil {return nil}
 dst:=image.NewRGBA(image.Rect(0,0,marketImageSize,marketImageSize))
 draw.CatmullRom.Scale(dst,dst.Bounds(),src,src.Bounds(),draw.Src,nil)
 return dst
})

func marketPoint(i int) (x,y int) {
 const edge=marketSideSteps
 switch {
 case i<edge:return i,edge
 case i<2*edge:return edge,2*edge-i
 case i<3*edge:return 3*edge-i,0
 default:return 0,i-3*edge
 }
}

// Zero denotes no visible token; the physical tile numbers start at one.
func marketVisiblePositions(b *marketBoard) (pos [5]uint8) {
 for s:=1;s<=b.count;s++ {if b.player[s].out==0 {pos[s]=uint8(b.player[s].pos+1)}}
 return
}

func marketDraw(b marketBoard, next gomokuStone, brand string) *gg.Context {
 if brand=="" {brand=gomokuTitle()}
 canvas:=image.NewRGBA(image.Rect(0,0,marketImageSize,marketImageSize))
 d:=gg.NewContextForRGBA(canvas)
 if bg:=marketBackdrop();bg!=nil {
  // The backdrop is opaque and immutable; copy it directly rather than blending.
  draw.Draw(canvas,canvas.Bounds(),bg,bg.Bounds().Min,draw.Src)
 } else {d.SetHexColor("#e8d8b9");d.Clear()}
 var face,small,heading font.Face=basicfont.Face7x13,basicfont.Face7x13,basicfont.Face7x13
 cjk:=false
 if f:=xiangqiChineseFont();f!=nil {
  if loaded,err:=xiangqiFontFace(f,26);err==nil{face=loaded;defer loaded.Close();cjk=true}
  if loaded,err:=xiangqiFontFace(f,19);err==nil{small=loaded;defer loaded.Close()}
  if loaded,err:=xiangqiFontFace(f,38);err==nil{heading=loaded;defer loaded.Close()}
 }
 const mid=marketImageSize/2
 const margin=(marketImageSize-marketSideSteps*marketTileSpacing)/2
 point:=func(i int)(float64,float64){x,y:=marketPoint(i);return float64(margin+marketTileSpacing*x),float64(margin+marketTileSpacing*y)}
 card:=func(x,y,w,h,r float64,fill,border string,width float64){
  d.DrawRoundedRectangle(x,y,w,h,r)
  d.SetHexColor(fill);d.FillPreserve()
  d.SetHexColor(border);d.SetLineWidth(width);d.Stroke()
 }
 title, legend := brand+" · "+marketModeName(b.housesEnabled), "地价 / 租金 · 色标为地块归属"
 if b.housesEnabled {
  legend = "地价 / 当前租金 · 色标为地块归属"
 }
 if !cjk {
  title, legend = "MARKET", "PRICE / RENT - OWNER COLOR"
  if b.housesEnabled {
   title, legend = "ADVANCED MARKET", "PRICE / CURRENT RENT - OWNER COLOR"
  }
 }
 card(mid-297,234,594,62,16,"#fff3ddf4","#9e7344",2)
 gomokuDrawTitle(d,heading,title,mid,265,550,"#50331e")
 height:=88.0
 if b.housesEnabled {height=113}
 card(mid-212,919,424,height,14,"#fff3ddf4","#9e7344",2)
 extraLabel(d,small,legend,mid,939,"#50331e")
 for s:=gomokuBlack;s<=4;s++ {marketDrawBadge(d,small,s,mid-197+float64(s-1)*100,958,94,30,cjk)}
 if b.housesEnabled {
  zones:="四区：01–07 / 08–14 / 15–21 / 22–28"
  if !cjk {zones="ZONES: 01-07 / 08-14 / 15-21 / 22-28"}
  extraLabel(d,small,zones,mid,1011,"#50331e")
 }
 // Route arrows fit in the gutters between cards, including the last-to-first edge.
 for i:=range marketTiles {
  x,y:=point(i);u,v:=point((i+1)%len(marketTiles))
  dx,dy:=(u-x)/marketTileSpacing,(v-y)/marketTileSpacing
  cx,cy:=(x+u)/2,(y+v)/2
  d.MoveTo(cx+5*dx,cy+5*dy)
  d.LineTo(cx-4*dx-6*dy,cy-4*dy+6*dx)
  d.LineTo(cx-4*dx+6*dy,cy-4*dy-6*dx)
  d.ClosePath();d.SetHexColor("#fff0c9");d.FillPreserve()
  d.SetHexColor("#805a37");d.SetLineWidth(1);d.Stroke()
 }
 for i,tile:=range marketTiles {
  x,y:=point(i)
  fill,border,section:="#fff4e2f6","#8c6a4d","#e8d3ab"
  switch {case i==0:fill,border,section="#f5e7bcf6","#9d6c2c","#e4c375";case tile.event():fill,border,section="#eee6f6f6","#816894","#d9c7ea";case tile.cost==0:fill,border,section="#eaf1daf6","#66805b","#c7d8a8"}
  owner:=b.owner[i]
  if owner!=0 {fill,border,section=marketPlayerTint[owner]+"f5",marketPlayerInk[owner],marketPlayerTint[owner]}
  active:=next!=0 && b.player[next].pos==i
  width:=2.0
  if active {border,width="#ba5329",5}
  card(x-71,y-71,142,142,13,fill,border,width)
  d.SetHexColor(section);d.DrawRoundedRectangle(x-60,y-60,120,27,8);d.Fill()
  tag:=fmt.Sprintf("%02d",i+1)
  if owner != 0 {
   switch {
   case b.housesEnabled && cjk:
    tag = fmt.Sprintf("%02d · %d号 · %d级", i+1, owner, b.houseLevel[i])
   case b.housesEnabled:
    tag = fmt.Sprintf("%02d / P%d / L%d", i+1, owner, b.houseLevel[i])
   case cjk:
    tag += fmt.Sprintf(" · %d 号地", owner)
   default:
    tag += fmt.Sprintf(" / P%d", owner)
   }
  }
  extraLabel(d, small, tag, x, y-47, "#473024")
  name, detail := tile.name, ""
  switch {
  case b.mortgage[i]>0:
   if cjk {detail=fmt.Sprintf("已抵押 %d",b.mortgage[i])} else {detail=fmt.Sprintf("PLEDGED %d",b.mortgage[i])}
  case tile.cost > 0:
   detail = fmt.Sprintf("%d / %d", tile.cost, b.currentRent(i))
  case i == 0:
   detail = fmt.Sprintf("+%d", marketLapCash)
  case tile.event():
   detail = "随机收支"
  default:
   detail = "—"
  }
  if !cjk {switch {case i==0:name="START";case tile.event():name,detail="EVENT","RANDOM";case tile.cost==0:name,detail="REST","-";default:name="SHOP"}}
  // Installed Chinese fonts may not offer a bold face on older Windows.
  for _, dx := range [...]float64{-.65, 0, .65} {extraLabel(d,face,name,x+dx,y-14,"#3b2b20")}
  extraLabel(d,small,detail,x,y+14,"#563a26")
  for s:=gomokuBlack;int(s)<=b.count;s++ {
   if b.round==0 || b.player[s].pos!=i || b.player[s].out!=0 {continue}
   xx:=x-45+float64(s-1)*30
   d.SetHexColor(marketPlayerInk[s]);d.DrawCircle(xx,y+46,12);d.Fill()
   if s==next {d.SetHexColor("#fff7a9");d.SetLineWidth(3);d.DrawCircle(xx,y+46,13);d.Stroke()}
   extraLabel(d,small,fmt.Sprint(s),xx,y+46,"#ffffff")
  }
 }
 return d
}
