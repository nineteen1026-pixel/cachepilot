package coalesce

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestVerifyLeaderCancellationDoesNotAbortHealthyWaiters(t *testing.T) {
	g := New[int](); started := make(chan struct{}); release := make(chan struct{})
	leaderCtx, cancel := context.WithCancel(context.Background())
	type result struct{ value int; err error }
	leader := make(chan result,1); waiter := make(chan result,1)
	go func(){ v, err, _ := g.Do(leaderCtx,"k",func(ctx context.Context)(int,error){ close(started); select { case <-release: return 7,nil; case <-ctx.Done(): return 0,ctx.Err() } }); leader<-result{v,err} }()
	<-started
	go func(){ v, err, _ := g.Do(context.Background(),"k",func(context.Context)(int,error){ return 99,nil }); waiter<-result{v,err} }()
	time.Sleep(20*time.Millisecond); cancel(); time.Sleep(20*time.Millisecond); close(release)
	lr := <-leader; wr := <-waiter
	if !errors.Is(lr.err, context.Canceled) { t.Fatalf("leader error=%v", lr.err) }
	if wr.err != nil || wr.value != 7 { t.Fatalf("healthy waiter value=%d err=%v", wr.value, wr.err) }
}
