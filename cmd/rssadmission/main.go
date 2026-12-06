package main

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "time"

 "github.com/chrisbirster/trendinary/internal/ingest/rss"
)

func main(){
 if len(os.Args)!=2 {fmt.Fprintln(os.Stderr,"usage: rssadmission HTTPS-FEED (trusted operator input only)");os.Exit(2)}
 ctx,cancel:=context.WithTimeout(context.Background(),25*time.Second)
 defer cancel()
 report,err:=rss.ProbeAdmission(ctx,nil,os.Args[1],time.Now())
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 if err=json.NewEncoder(os.Stdout).Encode(report);err!=nil{os.Exit(1)}
}
