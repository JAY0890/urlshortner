package randomgenerator

import (
	
	"math/rand/v2"
	
)



func GetRandom() string{
	
	var chars []byte

	for i:=97;i<=122;i++{
		chars = append(chars, byte(i))
	}

	for i := 48; i < 57; i++ {
		chars = append(chars, byte(i))
	}

	
	 var randomval [5]byte

	 for i := 0; i < 5; i++ {
		idx:=rand.IntN(len(chars))

		rval:=chars[idx]

		randomval[i]=rval
	 }

	 return string(randomval[:])
}