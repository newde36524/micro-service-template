package netserver

import (
	"fmt"
	"testing"
)

type testHandler struct {
	Temp string
}

func (h *testHandler) OnClose(ctx *ConnContext) {
	fmt.Println("OnClose befor", h.Temp)
	ctx.WithValue(h.Temp, h.Temp+"_value")
	ctx.Next()
	fmt.Println("OnClose after", ctx.Value(h.Temp))
}

func Test_Pipeline(t *testing.T) {
	/**
	output:
		OnClose befor A
		OnClose befor B
		OnClose befor C
		OnClose after C_value
		OnClose after B_value
		OnClose after A_value
	**/
	pipe := pipeLine[OnClose]{}
	pipe.regist(&testHandler{Temp: "A"})
	pipe.regist(&testHandler{Temp: "B"})
	pipe.regist(&testHandler{Temp: "C"})
	pipe.schedule(func(h OnClose, ctx *ConnContext) {
		h.OnClose(ctx)
	}, new(ConnContext))
}
