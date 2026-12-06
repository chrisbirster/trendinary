package rss

import (
 "context"
 "fmt"
 "net"
 "net/http"
 "net/url"
 "strings"
 "time"

 "github.com/chrisbirster/trendinary/internal/ingest/httpbudget"
)

type AdmissionReport struct {
 Bytes int `json:"bytes"`
 Items int `json:"items"`
 Fresh int `json:"fresh"`
 Duplicates int `json:"duplicates"`
}

// ProbeAdmission is an operator-only diagnostic, not a license approval.
// No redirects, article downloads, credentials, or retries.
func ProbeAdmission(ctx context.Context, client *http.Client, raw string, now time.Time) (AdmissionReport,error) {
 var report AdmissionReport
 u, err := url.Parse(raw)
 if err != nil || len(raw)>2048 || u.Scheme!="https" || u.User!=nil || u.Hostname()=="" || u.Port()!="" || u.Fragment!="" || net.ParseIP(u.Hostname())!=nil || !strings.Contains(u.Hostname(),".") || strings.HasSuffix(u.Hostname(),".local") {
  return report,fmt.Errorf("expected public HTTPS feed URL")
 }
 if client==nil { client=httpbudget.NewClient(10*time.Second) }
 c:=*client
 c.Timeout=10*time.Second
 c.Jar=nil
 c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 get:=func(address string,limit int64)([]byte,error){
  req,err:=http.NewRequestWithContext(ctx,http.MethodGet,address,nil)
  if err!=nil{return nil,err}
  req.Header.Set("User-Agent","Trendinary (+https://trendinary.com; public-discovery)")
  resp,err:=c.Do(req)
  if err!=nil{return nil,err}
  defer resp.Body.Close()
  if resp.StatusCode!=200{return nil,fmt.Errorf("HTTP %d",resp.StatusCode)}
  return httpbudget.ReadAll(resp.Body,limit)
 }
 robots,err:=get("https://"+u.Host+"/robots.txt",64<<10)
 if err!=nil{return report,fmt.Errorf("robots review required: %w",err)}
 // Conservative subset: reject any nonempty disallow, wildcard,
 // crawl-delay or unknown directive regardless of agent. Human review
 // is required for complex policies; never infer permission from them.
 for _,line:=range strings.Split(string(robots),"\n"){
  line=strings.TrimSpace(strings.SplitN(line,"#",2)[0])
  if line==""{continue}
  key,value,ok:=strings.Cut(line,":")
  if !ok{return report,fmt.Errorf("unsupported robots syntax")}
  switch strings.ToLower(strings.TrimSpace(key)){
  case "user-agent","allow","sitemap":
  case "disallow":
   if strings.TrimSpace(value)!=""{return report,fmt.Errorf("robots restriction requires manual review")}
  default:return report,fmt.Errorf("robots directive requires manual review")
  }
 }
 data,err:=get(raw,httpbudget.MaxFeedBytes)
 if err!=nil{return report,err}
 report.Bytes=len(data)
 values,err:=parseFeed(raw,data)
 if err!=nil{return report,err}
 if len(values)==0 || len(values)>250{return report,fmt.Errorf("feed item count outside admission budget")}
 seen:=map[string]bool{}
 for _,v:=range values{
  link,e:=url.Parse(v.URL)
  at,e2:=time.Parse(time.RFC3339,v.PublishedAt)
  if e!=nil || link.Scheme!="https" || link.Hostname()=="" || link.User!=nil || e2!=nil || at.After(now.Add(5*time.Minute)) || strings.TrimSpace(v.Title)=="" || v.ID=="" {return report,fmt.Errorf("invalid item identity, URL, title or timestamp")}
  report.Items++
  if seen[v.ID]{report.Duplicates++;continue}
  seen[v.ID]=true
  if now.Sub(at)<=7*24*time.Hour{report.Fresh++}
 }
 if report.Duplicates>0 || report.Fresh==0{return report,fmt.Errorf("duplicate or stale feed")}
 return report,nil
}
