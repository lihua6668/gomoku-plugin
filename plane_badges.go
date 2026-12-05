package main

import (
 "fmt"
 "time"
)

const sideBadgeWidth = 48
const sideBadgeHeight = 24

func planeSideName(s gomokuStone) string { return planeChess.sideName(s)+"方" }

func planeSideColor(s gomokuStone) string {
 if s==gomokuWhite {return "#9a413a"}
 return "#19685b"
}

func gomokuSideBadgeStyle(game chessKind,s gomokuStone) (label,background,ink string) {
 if isPlaneGame(game) {return planeSideName(s),planeSideColor(s),"#ffffff"}
 if s==gomokuWhite {return s.name(),"#f7f2e8","#24272b"}
 return s.name(),"#252b31","#ffffff"
}

func gomokuFillSideBadges(bee *BeeAPI, robot string, n *gomokuNotice) {
 for s:=gomokuBlack;s<=gomokuWhite;s++ {
  if n.players[s]=="" {continue}
  if b:=n.sideBadges[s]; b.url!="" && time.Now().Before(b.refresh) {continue}
  n.sideBadges[s]=marketBadgeFor(bee,marketBadgeKey{robot:robot,side:s,game:n.game})
 }
}

func gomokuSideLabel(n gomokuNotice, s gomokuStone, markdown bool) string {
 label,_,_:=gomokuSideBadgeStyle(n.game,s)
 if !markdown {return "【"+label+"】"}
 if b:=n.sideBadges[s];b.url!="" {
  label=fmt.Sprintf("![#%dpx #%dpx](%s)",sideBadgeWidth,sideBadgeHeight,b.url)
 } else {label="`"+label+"`"}
 if avatar:=n.avatars[s];avatar!="" {label="![#24px #24px]("+avatar+") "+label}
 return label
}
