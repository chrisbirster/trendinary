package rss

import (
 "context"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)

type admissionTransport func(*http.Request)(*http.Response,error)
func(f admissionTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestAdmissionProbe(t *testing.T){
 const good=`<rss><channel><title>Culture</title><item><title>Example culture</title><link>https://example.org/story</link><pubDate>Sat, 05 Dec 2026 12:00:00 GMT</pubDate></item></channel></rss>`
 for _,tc:=range []struct{name,robots,feed string;status int;ok bool}{
  {"good","User-agent: *\nDisallow:",good,200,true},
  {"denied","User-agent: *\nDisallow: /",good,200,false},
  {"redirect","User-agent: *",good,302,false},
  {"oversize","User-agent: *",strings.Repeat("x",1<<20+1),200,false},
  {"invalid","User-agent: *","<html/>",200,false},
  {"stale","User-agent: *",strings.ReplaceAll(good,"05 Dec 2026","05 Nov 2026"),200,false},
 }{t.Run(tc.name,func(t *testing.T){
  calls:=0
  client:=&http.Client{Transport:admissionTransport(func(r *http.Request)(*http.Response,error){
   calls++
   body,status:=tc.feed,tc.status
   if r.URL.Path=="/robots.txt"{body,status=tc.robots,200}
   return &http.Response{StatusCode:status,Header:make(http.Header),Body:io.NopCloser(strings.NewReader(body))},nil
  })}
  report,err:=ProbeAdmission(context.Background(),client,"https://example.org/feed",time.Date(2026,12,5,18,0,0,0,time.UTC))
  if (err==nil)!=tc.ok{t.Fatalf("report=%+v err=%v",report,err)}
  if calls>2 || (tc.name=="denied" && calls!=1){t.Fatal("unexpected requests")}
 })}
}
