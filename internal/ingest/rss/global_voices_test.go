package rss

import (
 "context"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)

const gvFixture = `<rss xmlns:dc="http://purl.org/dc/elements/1.1/"><channel><title>Global Voices</title><item><title>Culture fixture</title><link>https://globalvoices.org/2026/12/05/story/</link><dc:creator>Fixture Author</dc:creator><pubDate>Sat, 05 Dec 2026 12:00:00 GMT</pubDate><description>DO NOT RETAIN</description></item></channel></rss>`
func TestGlobalVoicesMetadataAndCadence(t *testing.T){
 calls:=0
 waited:=false
 g:=NewGlobalVoices(&http.Client{Transport:admissionTransport(func(r *http.Request)(*http.Response,error){
  calls++
  body:="User-agent: *\nDisallow: /wp-admin/\nDisallow: /wp-includes/\nDisallow: /site/\nCrawl-delay: 10"
  if r.URL.Path=="/feed/"{if !waited{t.Fatal("crawl delay bypassed")};body=gvFixture}
  return &http.Response{StatusCode:200,Header:make(http.Header),Body:io.NopCloser(strings.NewReader(body))},nil
 })})
 now:=time.Date(2026,12,5,18,0,0,0,time.UTC)
 g.now=func()time.Time{return now}
 g.wait=func(_ context.Context,d time.Duration)error{if d!=10*time.Second{t.Fatal(d)};waited=true;return nil}
 values,err:=g.Discover(context.Background())
 if err!=nil || len(values)!=1{t.Fatalf("values=%v err=%v",values,err)}
 v:=values[0]
 if v.Text!="" || v.Author!="Fixture Author" || v.Source.Name!="Global Voices" || v.URL!="https://globalvoices.org/2026/12/05/story/" || v.DiscoveryChannel!="global-voices" || v.Engagement.Score!=0{t.Fatalf("bad metadata: %+v",v)}
 now=now.Add(time.Minute)
 if _,err=g.Discover(context.Background());err==nil || calls!=2{t.Fatal("hourly retry guard bypassed")}
}
func TestGlobalVoicesRejectsUnattributedAndStale(t *testing.T){
 now:=time.Date(2026,12,5,18,0,0,0,time.UTC)
 for _,v:=range []string{strings.ReplaceAll(gvFixture,"Fixture Author",""),strings.ReplaceAll(gvFixture,"05 Dec 2026","05 Nov 2026"),strings.ReplaceAll(gvFixture,"https://globalvoices.org/","https://other.example/")}{
  if _,err:=parseGlobalVoices([]byte(v),now);err==nil{t.Fatal("unsafe item accepted")}
 }
}
func TestGlobalVoicesRobotsRestrictions(t *testing.T){
 for _,v:=range []string{"Disallow: /feed/","Disallow: /","Crawl-delay: 20","Disallow: /*"}{
  if _,err:=globalVoicesDelay([]byte(v));err==nil{t.Fatalf("accepted %q",v)}
 }
}
