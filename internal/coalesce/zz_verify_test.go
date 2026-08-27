package coalesce

import (
	"context"
	"testing"
	"time"
)

func TestVerifyPanicDoesNotPoisonCoalescedKey(t *testing.T) {
	g:=New[int]()
	func(){ defer func(){ if recover()==nil { t.Fatal("panic was not propagated") } }(); _,_,_=g.Do(context.Background(),"k",func(context.Context)(int,error){ panic("boom") }) }()
	if stats:=g.Stats(); stats.Active!=0 { t.Fatalf("panic left active call: %+v",stats) }
	ctx,cancel:=context.WithTimeout(context.Background(),100*time.Millisecond); defer cancel()
	value,err,shared:=g.Do(ctx,"k",func(context.Context)(int,error){return 9,nil})
	if err!=nil || value!=9 || shared { t.Fatalf("second call value=%d err=%v shared=%v",value,err,shared) }
}
