package main

import (
 "fmt"
 "os"
 "sync"
 "time"

 "github.com/fogleman/gg"
 "golang.org/x/image/font"
 "golang.org/x/image/font/basicfont"
)

const (
 marketBadgeWidth = 104
 marketBadgeHeight = 30
 marketBadgeRetry = 45 * time.Second
 marketBadgeLifetime = 30 * time.Minute
)

type marketBadge struct {
 url string
 refresh time.Time
}

type marketBadgeKey struct {
 robot string
 side gomokuStone
 game chessKind
}

// Cache only the media URL and retry time, never a Bee callback or a local path.
var marketBadgeCache = struct {
 sync.Mutex
 entries map[marketBadgeKey]marketBadge
}{entries: make(map[marketBadgeKey]marketBadge)}

var marketPlayerInk = [...]string{"", "#bb374e", "#ae731c", "#285bb0", "#2c805b"}
var marketPlayerTint = [...]string{"", "#f6aeae", "#f5dc80", "#a8c8ff", "#a9e5b9"}

func marketDrawBadge(d *gg.Context, face font.Face, side gomokuStone, x,y,w,h float64, chinese bool) {
 d.DrawRoundedRectangle(x,y,w,h,4)
 d.SetHexColor(marketPlayerInk[side]);d.Fill()
 label:=marketBadgeText(side)
 if !chinese {label=fmt.Sprintf("P%d - %s",side,[5]string{"","RED","GOLD","BLUE","GREEN"}[side])}
 extraLabel(d,face,label,x+w/2,y+h/2,"#ffffff")
}

func marketFillBadges(bee *BeeAPI, robot string, n *gomokuNotice) {
 for s:=gomokuBlack;int(s)<=n.market.count;s++ {
  if b:=n.marketBadges[s];b.url!="" && time.Now().Before(b.refresh) {continue}
  n.marketBadges[s]=marketBadgeFor(bee,marketBadgeKey{robot:robot,side:s})
 }
}

func marketBadgeFor(bee *BeeAPI,key marketBadgeKey) marketBadge {
 now:=time.Now()
 marketBadgeCache.Lock()
 if badge,ok:=marketBadgeCache.entries[key];ok && now.Before(badge.refresh) {
  marketBadgeCache.Unlock()
  return badge
 }
 for k,b:=range marketBadgeCache.entries {if !now.Before(b.refresh) {delete(marketBadgeCache.entries,k)}}
 marketBadgeCache.entries[key]=marketBadge{refresh:now.Add(marketBadgeRetry)}
 marketBadgeCache.Unlock()
 url:=marketUploadBadge(bee,key)
 if url=="" {return marketBadge{}}
 badge:=marketBadge{url:url,refresh:time.Now().Add(marketBadgeLifetime)}
 marketBadgeCache.Lock()
 marketBadgeCache.entries[key]=badge
 marketBadgeCache.Unlock()
 return badge
}

func marketUploadBadge(bee *BeeAPI,key marketBadgeKey) string {
 dir,err:=bee.GetAppDataDir()
 if err!=nil || dir=="" {return ""}
 f,err:=os.CreateTemp(dir,"chess-badge-*.png")
 if err!=nil {return ""}
 path:=f.Name()
 defer os.Remove(path)
 width,height:=marketBadgeWidth,marketBadgeHeight
 if isPlaneGame(key.game) || key.game==mineChess {width,height=sideBadgeWidth,sideBadgeHeight}
 d:=gg.NewContext(width*2,height*2)
 var face font.Face=basicfont.Face7x13
 chinese:=false
 if src:=xiangqiChineseFont();src!=nil {
  if loaded,err:=xiangqiFontFace(src,29);err==nil {face=loaded;chinese=true;defer loaded.Close()}
 }
 // Keep the number and Chinese color in plain text rather than uploading a tiny fallback label.
 if !chinese {_=f.Close();return ""}
 if isPlaneGame(key.game) || key.game==mineChess {
  label,background,ink:=gomokuSideBadgeStyle(key.game,key.side)
  d.DrawRectangle(1,1,float64(d.Width()-2),float64(d.Height()-2))
  d.SetHexColor(background);d.FillPreserve()
  d.SetHexColor("#727a78");d.SetLineWidth(2);d.Stroke()
  extraLabel(d,face,label,float64(d.Width())/2,float64(d.Height())/2,ink)
 } else {marketDrawBadge(d,face,key.side,1,1,float64(d.Width()-2),float64(d.Height()-2),chinese)}
 err=d.EncodePNG(f)
 if closeErr:=f.Close();err!=nil || closeErr!=nil {return ""}
 if raw,err:=bee.ctx.UploadImage(path);err==nil {
  if url:=gomokuUploadedImageURL(raw);url!="" {return url}
 }
 if raw,err:=bee.TextImage(path);err==nil {return gomokuUploadedImageURL(raw)}
 return ""
}
