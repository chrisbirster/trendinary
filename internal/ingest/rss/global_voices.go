package rss

import (
 "context"
 "encoding/xml"
 "fmt"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/chrisbirster/trendinary/internal/ingest/httpbudget"
 "github.com/chrisbirster/trendinary/internal/model"
)

const globalVoicesFeed = "https://globalvoices.org/feed/"
const globalVoicesLimit = 20

// GlobalVoices is a fixed-origin, metadata-only collector. Its hourly guard
// consumes the opportunity before any request, including canceled attempts.
type GlobalVoices struct {
 mu sync.Mutex
 client *http.Client
 now func() time.Time
 wait func(context.Context,time.Duration) error
 next time.Time
 inFlight bool
 requests int64
}

func NewGlobalVoices(client *http.Client) *GlobalVoices {
 if client==nil {client=httpbudget.NewClient(5*time.Second)}
 c:=*client
 c.Timeout=5*time.Second
 c.Jar=nil
 c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 return &GlobalVoices{client:&c,now:time.Now,wait:func(ctx context.Context,d time.Duration)error{
  timer:=time.NewTimer(d)
  defer timer.Stop()
  select{case <-ctx.Done():return ctx.Err();case <-timer.C:return nil}
 }}
}
func(g *GlobalVoices)Name()string{return "Global Voices"}
func(g *GlobalVoices)RequestDiagnostics()(int64,int64){
 g.mu.Lock();defer g.mu.Unlock();return g.requests,0
}
func(g *GlobalVoices)get(ctx context.Context,address string,limit int64)([]byte,error){
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,address,nil)
 if err!=nil{return nil,err}
 req.Header.Set("User-Agent","Trendinary (+https://trendinary.com; public-discovery)")
 g.mu.Lock();g.requests++;g.mu.Unlock()
 res,err:=g.client.Do(req)
 if err!=nil{return nil,err}
 defer res.Body.Close()
 if res.StatusCode!=200{return nil,fmt.Errorf("Global Voices HTTP %d",res.StatusCode)}
 return httpbudget.ReadAll(res.Body,limit)
}
// Reject unfamiliar robots directives and any path restriction that may
// cover /feed/. Review other policies manually rather than overriding them.
func globalVoicesDelay(data []byte)(time.Duration,error){
 delay:=10*time.Second
 for _,line:=range strings.Split(string(data),"\n"){
  line=strings.TrimSpace(strings.SplitN(line,"#",2)[0])
  if line==""{continue}
  k,v,ok:=strings.Cut(line,":")
  if !ok{return 0,fmt.Errorf("invalid robots policy")}
  v=strings.TrimSpace(v)
  switch strings.ToLower(strings.TrimSpace(k)){
  case "user-agent","allow","sitemap":
  case "disallow":
   if v!="" && (strings.ContainsAny(v,"*$%") || strings.HasPrefix("/feed/",v)){return 0,fmt.Errorf("Global Voices robots restriction")}
  case "crawl-delay":
   n,err:=strconv.ParseFloat(v,64)
   if err!=nil || !(n>=0 && n<=10){return 0,fmt.Errorf("robots delay requires manual review")}
  default:return 0,fmt.Errorf("unreviewed robots directive")
  }
 }
 return delay,nil
}
func(g *GlobalVoices)Discover(ctx context.Context)([]model.Signal,error){
 if err:=ctx.Err();err!=nil{return nil,err}
 g.mu.Lock()
 now:=g.now()
 if g.inFlight || now.Before(g.next){g.mu.Unlock();return nil,fmt.Errorf("Global Voices minimum polling interval")}
 g.next=now.Add(time.Hour)
 g.inFlight=true
 g.mu.Unlock()
 defer func(){g.mu.Lock();g.inFlight=false;g.mu.Unlock()}()
 robots,err:=g.get(ctx,"https://globalvoices.org/robots.txt",64<<10)
 if err!=nil{return nil,err}
 delay,err:=globalVoicesDelay(robots)
 if err!=nil{return nil,err}
 if err=g.wait(ctx,delay);err!=nil{return nil,err}
 data,err:=g.get(ctx,globalVoicesFeed,httpbudget.MaxFeedBytes)
 if err!=nil{return nil,err}
 return parseGlobalVoices(data,g.now())
}
func parseGlobalVoices(data []byte,now time.Time)([]model.Signal,error){
 var doc struct{
  XMLName xml.Name `xml:"rss"`
  Channel struct{
   Title string `xml:"title"`
   Items []struct{
    Title string `xml:"title"`
    Link string `xml:"link"`
    Creator string `xml:"http://purl.org/dc/elements/1.1/ creator"`
    PubDate string `xml:"pubDate"`
   } `xml:"item"`
  } `xml:"channel"`
 }
 if err:=xml.Unmarshal(data,&doc);err!=nil{return nil,err}
 if strings.TrimSpace(doc.Channel.Title)!="Global Voices"{return nil,fmt.Errorf("unexpected Global Voices channel")}
 out:=make([]model.Signal,0,globalVoicesLimit)
 seen:=map[string]bool{}
 for _,item:=range doc.Channel.Items{
  title,author:=strings.TrimSpace(item.Title),strings.TrimSpace(item.Creator)
  link,err:=url.Parse(strings.TrimSpace(item.Link))
  published:=parseTime(item.PubDate)
  at,err2:=time.Parse(time.RFC3339,published)
  if err!=nil || link.Scheme!="https" || link.Host!="globalvoices.org" || link.User!=nil ||
   link.Path=="" || link.Path=="/" || len(link.String())>1024 ||
   title=="" || len(title)>512 || author=="" || len(author)>128 ||
   err2!=nil || at.After(now) || now.Sub(at)>7*24*time.Hour {continue}
  link.Fragment=""
  canonical:=link.String()
  if seen[canonical]{continue}
  seen[canonical]=true
  // No description, full article, media, or synthetic engagement.
  v:=signal("Global Voices",canonical,title,"",author,published)
  v.DiscoveryChannel="global-voices"
  out=append(out,v)
  if len(out)==globalVoicesLimit{break}
 }
 if len(out)==0{return nil,fmt.Errorf("no fresh attributed Global Voices headlines")}
 return out,nil
}
