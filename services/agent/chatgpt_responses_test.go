package agent

import (
    "context"
    "encoding/json"
    "strings"
    "testing"
)

func TestSubscriptionPayloadUsesPublicResponsesContract(t *testing.T) {
    c:=completion{Mode:"agent",Model:"test",Messages:[]message{{Role:"user",Content:"hello"},{Role:"assistant",ToolCalls:[]toolCall{{ID:"call_1",Type:"function",Function:functionCall{Name:"search_workspace",Arguments:`{"query":"report"}`}}}},{Role:"tool",ToolCallID:"call_1",Content:"result"}}}
    p:=subscriptionPayload(c,"instructions")
    if p["store"]!=false || p["stream"]!=true || p["instructions"]!="instructions" || p["max_tokens"]!=nil || p["previous_response_id"]!=nil {t.Fatal("invalid subscription request")}
    raw,_:=json.Marshal(p)
    for _,part:=range []string{`"type":"namespace"`,`"name":"milo"`,`"type":"function_call_output"`,`"call_id":"call_1"`} {if !strings.Contains(string(raw),part){t.Fatal("missing",part)}}
}

func TestSubscriptionStreamRequiresCompletedEventAndValidTool(t *testing.T) {
    delta:=event(`{"type":"response.output_text.delta","delta":"Hi"}`)
    final:=event(`{"type":"response.completed","response":{"status":"completed","output":[{"type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":"Hi"}]}]}}`)
    var snapshot string
    reply,err:=readSubscriptionStream(context.Background(),strings.NewReader(delta+final),func(s string){snapshot=s})
    if err!=nil || reply.Content!="Hi" || snapshot!="Hi"{t.Fatalf("unexpected result %v %v",reply,err)}
    for _,bad:=range []string{delta,delta+event("[DONE]"),delta+event(`{"type":"response.failed"}`),delta+event(`{"type":"response.incomplete"}`)} {
        if _,err:=readSubscriptionStream(context.Background(),strings.NewReader(bad),func(string){});err==nil{t.Fatal("partial response accepted")}
    }
    call:=event(`{"type":"response.completed","response":{"status":"completed","output":[{"type":"function_call","namespace":"milo","call_id":"call_1","name":"run_action","arguments":"{\"id\":\"test.create\",\"args\":{}}"}]}}`)
    reply,err=readSubscriptionStream(context.Background(),strings.NewReader(call),func(string){})
    if err!=nil{t.Fatal(err)}
    if _,err:=encodeReply(completion{Mode:"ask"},reply);err==nil{t.Fatal("forbidden tool accepted")}
    if _,err:=encodeReply(completion{Mode:"agent",Actions:[]actionInfo{{ID:"test.create"}}},reply);err!=nil{t.Fatal("allowed tool rejected",err)}
}
