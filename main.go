package main

import (
	"fmt"
	"math"
)

func main() {
	a := 15
b := 12
	P := 4 * a
	fmt.Println(P)

	S := a*a
	fmt.Println(S)

S = a * b
fmt.Println(S)

P = 2 * (a+b)
fmt.Println(P)

d := 18.0
Pi := 3.14
L := Pi * d 
fmt.Println(L)

a = 7
V := a * a*a
S = 6 * (a*a)
fmt.Println(V,",",S)

a = 16
b = 17
c := 18
V = a * b * c
S = 2* (a*b+b*c+c*a)
fmt.Println(V,",",S)

R := 27.0
L = 2*Pi*R
G := Pi * R * R
fmt.Println(L,",",G)

a = 15
b= 19
H := (a+b)/2
fmt.Println(H) 

o:= 18.0
n := 10.0
U := math.Sqrt(o*n)
fmt.Println(U)

v := 19.0
q := 12.0
Summa := v + q
Rasnost := v - q
Proizvedenie := v * q
Chastnoe := v / q
fmt.Println(Summa,",",Rasnost,",",Proizvedenie,",",Chastnoe)
} 
