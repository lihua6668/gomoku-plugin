package main

import _ "embed"

//go:embed assets/548340ea-2993-430f-99f6-7f44a4856335/resource.png
var drinkBanquetPNG []byte

//go:embed assets/fbb6ec75-eced-4357-bf7a-53fe0d6ec7fa/resource.png
var drinkSafeOddPNG []byte

//go:embed assets/b4a18b2c-d497-43ea-9589-e84b4b9d7a71/resource.png
var drinkSafeEvenPNG []byte

//go:embed assets/3fa17457-2873-4b1a-b5ff-cabc1029c23c/resource.png
var drinkFinalPNG []byte

const drinkArtWidth, drinkArtHeight = 750, 500

func drinkPanelVariant(n gomokuNotice) int {
 if n.stage==gomokuFinished && n.drink.poisoned {return 3}
 if n.stage!=gomokuPlaying || n.drink.cups==0 {return 0}
 if n.drink.cups%2==1 {return 1}
 return 2
}

func drinkPanelPNG(n gomokuNotice) []byte {
 return [4][]byte{drinkBanquetPNG,drinkSafeOddPNG,drinkSafeEvenPNG,drinkFinalPNG}[drinkPanelVariant(n)]
}
