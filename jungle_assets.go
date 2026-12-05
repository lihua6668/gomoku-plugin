package main

import (
 "bytes"
 _ "embed"
 "image"
 "image/png"
 "sync"

 "github.com/disintegration/imaging"
)

//go:embed assets/7bb9a167-977f-44c2-865b-44742ad9330e/resource.png
var jungleElephantPNG []byte

//go:embed assets/602aa76f-5e56-458e-bbc9-c671599b378d/resource.png
var jungleLionPNG []byte

//go:embed assets/6f954e8a-3786-4f9e-a9c2-0380269d7b5c/resource.png
var jungleTigerPNG []byte

//go:embed assets/5d7d6ad1-6797-48fa-932e-046e3182e7c0/resource.png
var jungleLeopardPNG []byte

//go:embed assets/4b8a132f-d48e-4a20-8339-f40a0e14ebb3/resource.png
var jungleWolfPNG []byte

//go:embed assets/ddcfbb2d-7a46-4c8b-a850-8ca15ab7eb3d/resource.png
var jungleDogPNG []byte

//go:embed assets/9d4d5703-f186-457e-b963-bef0d10f5889/resource.png
var jungleCatPNG []byte

//go:embed assets/c3e5f192-bdcd-4940-90f6-d16f64eebd22/resource.png
var jungleRatPNG []byte

type jungleArt struct {
 icons [jungleElephant+1]image.Image
 ready bool
}

var jungleLoadArt = sync.OnceValue(func() jungleArt {
 var art jungleArt
 for role, data := range [...][]byte{jungleRat:jungleRatPNG, jungleCat:jungleCatPNG, jungleDog:jungleDogPNG, jungleWolf:jungleWolfPNG, jungleLeopard:jungleLeopardPNG, jungleTiger:jungleTigerPNG, jungleLion:jungleLionPNG, jungleElephant:jungleElephantPNG} {
  if role == 0 { continue }
  im, err := png.Decode(bytes.NewReader(data))
  if err != nil { continue }
  art.icons[role] = imaging.Fit(im, 50, 50, imaging.Lanczos)
 }
 art.ready = true
 for _, im := range art.icons[1:] { if im == nil { art.ready = false; break } }
 return art
})
