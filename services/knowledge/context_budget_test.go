package knowledge

import (
	"context"
	"errors"
	"testing"
)

func TestContextProviderCallLimitReservesFinalVerification(t *testing.T) {
	budget := &providerBudget{}
	ctx := context.WithValue(t.Context(),providerBudgetKey{},budget)
	for i:=0;i<MaxContextProviderCalls-contextVerificationReserve;i++ {
		if err:=reserveContextProviderCall(ctx,false);err!=nil {t.Fatal(err)}
	}
	if err:=reserveContextProviderCall(ctx,true);!errors.Is(err,ErrAIContextBudget) || !contextProviderBudgetExhausted(ctx) {t.Fatal("unbounded content call",err)}
	for i:=0;i<contextVerificationReserve;i++ {
		if err:=reserveContextProviderCall(verificationContext(ctx),false);err!=nil {t.Fatal(err)}
	}
	if err:=reserveContextProviderCall(verificationContext(ctx),false);!errors.Is(err,ErrAIContextBudget) {t.Fatal("hard limit exceeded",err)}
	if budget.calls.Load()!=MaxContextProviderCalls || budget.contentReads.Load()!=0 {t.Fatal("wrong counter")}
	cancelled,cancel:=context.WithCancel(ctx)
	cancel()
	if err:=reserveContextProviderCall(cancelled,false);!errors.Is(err,context.Canceled) {t.Fatal(err)}
}
