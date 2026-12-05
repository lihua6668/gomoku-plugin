package main

// One quarter of the reference's 52-space circuit. The two triangles in
// the inner bend are separate spaces; the outer bevels count once each.
const (
 flightQuarterSize = 13
 flightTrackSize = 4 * flightQuarterSize
 flightHomeGate = 49
 flightFinish = flightHomeGate + 6
 flightExpressFrom = 17
 flightExpressTo = flightExpressFrom + 12
 flightGridEnd = 12
)

type flightSite struct {
 cell gomokuPoint
 part int // 0 full tile, 1 outer bevel, 2/3 inner triangles, 4 center finish
 rotation int
}

var flightQuarter = [flightQuarterSize]flightSite{
 {cell:gomokuPoint{9,0},part:1},
 {cell:gomokuPoint{9,1}}, {cell:gomokuPoint{9,2}},
 {cell:gomokuPoint{9,3},part:2}, {cell:gomokuPoint{9,3},part:3},
 {cell:gomokuPoint{10,3}}, {cell:gomokuPoint{11,3}}, {cell:gomokuPoint{12,3},part:1},
 {cell:gomokuPoint{12,4}}, {cell:gomokuPoint{12,5}}, {cell:gomokuPoint{12,6}},
 {cell:gomokuPoint{12,7}}, {cell:gomokuPoint{12,8}},
}

func flightRotate(p gomokuPoint, n int) gomokuPoint {
 for i:=0;i<n;i++ {p=gomokuPoint{flightGridEnd-p.y,p.x}}
 return p
}

func flightTrack(s gomokuStone, p int) int {return ((int(s)-1)*flightQuarterSize+p)%flightTrackSize}
func flightOuter(i int) flightSite {
 site:=flightQuarter[i%flightQuarterSize]
 site.rotation=i/flightQuarterSize
 site.cell=flightRotate(site.cell,site.rotation)
 return site
}
func flightApproach(s,p int) flightSite {
 rotation:=s-1
 part:=0
 if p==flightFinish {part=4}
 return flightSite{flightRotate(gomokuPoint{6,p-flightHomeGate},rotation),part,rotation}
}

// Index 1 is red's launch space. Each consecutive outer space changes
// color and rotating one arm advances one color, so these stay in sync.
func flightTrackColor(i int) int {return (i+3)%4+1}
