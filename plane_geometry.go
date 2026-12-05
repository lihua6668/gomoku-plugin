package main

import (
 "math/rand/v2"
 "strconv"
 "strings"
)

// Nose coordinates are (0,0). Each row lists the occupied columns relative to the nose.
var planePatterns = [... ]string{
 "0/-2,-1,0,1,2/0/-1,0,1",
 "0/0/-2,-1,0,1,2/-1,0,1",
 "0/-1,0,1/-2,-1,0,1,2/0",
 "0/-1,0,1/0/-2,-1,0,1,2",
 "0/0/-1,0,1/-2,-1,0,1,2",
 "0/-2,-1,0,1,2/-1,0,1/0",
 "0/-1,0,1/-1,0,1/-1,0,1",
 "0/0/-2,-1,0,1,2/0/0/0",
 "0/-2,-1,0,1,2/0/0/0/0",
 "0/0/0/-2,-1,0,1,2/0/0",
 "0/-3,-2,-1,0,1,2,3/0/0",
 "0/0/-3,-2,-1,0,1,2,3/0",
 "0/-1,0,1/-1,0,1/0/-1,0",
 "0/-2,-1,0,1/0/-1,0,1,2",
 "0/-1,0,1/-2,-1,0,1,2/1",
}
var planeTemplates = func() [len(planePatterns)][planeCellCount]gomokuPoint {
 var a [len(planePatterns)][planeCellCount]gomokuPoint
 for i,s:=range planePatterns { j:=0;for y,row:=range strings.Split(s,"/"){for _,v:=range strings.Split(row,","){x,err:=strconv.Atoi(v);if err!=nil || j>=10{panic("invalid plane template")};a[i][j]=gomokuPoint{x,y};j++}};if j!=10{panic("invalid plane template size")} }
 return a
}()
type planePiece struct { X,Y,Dir,Model int }
func planeHasModel(n int)bool{return n>=1 && n<=len(planeTemplates)}
func planeModelOffsets(model,dir int)[planeCellCount]gomokuPoint{
 cells:=planeTemplates[model-1]
 for i,p:=range cells {cells[i]=planeRotateOffset(p,dir)}
 return cells
}
func (b planePlacement) capacity()uint8{if b.limit!=0{return b.limit};return b.spec.fleet()}
func (b planePublic) capacity()uint8{if b.limit!=0{return b.limit};return b.spec.fleet()}

// Bounded random sampling, with a guaranteed legal 1-model layout fallback.
func planeGenerate(spec boardSpec,count uint8,avoid planeGrid)planePlacement{
 if !spec.valid() || count<2 || count>3{return planePlacement{}}
 for attempt:=0;attempt<16;attempt++{
  b:=planePlacement{spec:spec,limit:count}
  for trial:=0;trial<180 && b.count<count;trial++{
   b.addModel(gomokuPoint{rand.IntN(int(spec)),rand.IntN(int(spec))},rand.IntN(4),1+rand.IntN(len(planeTemplates)))
  }
  if b.count==count && b.cells!=avoid{return b}
 }
 for shift:=0;shift<=1;shift++{
  b:=planePlacement{spec:spec,limit:count}
  candidates:=[...]gomokuPoint{{2,shift},{7,shift},{2,5+shift}}
  for _,p:=range candidates[:count]{ b.addModel(p,0,1) }
  if b.count==count && b.cells!=avoid{return b}
 }
 return planePlacement{}
}
