package main

import (
 "bytes"
 _ "embed"
 "image"
 "image/png"
 "sync"

 "golang.org/x/image/draw"
)

//go:embed assets/eed555b1-8fda-41a0-8335-49acd49947b1/resource.png
var flightBackdropPNG []byte

var flightBackdrop = sync.OnceValue(func() image.Image {
 src, err := png.Decode(bytes.NewReader(flightBackdropPNG))
 if err != nil { return nil }
 dst := image.NewRGBA(image.Rect(0,0,flightImageWidth,flightImageHeight))
 draw.ApproxBiLinear.Scale(dst,dst.Bounds(),src,src.Bounds(),draw.Src,nil)
 return dst
})
