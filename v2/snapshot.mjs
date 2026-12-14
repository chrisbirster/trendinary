// Pure, in-memory checks. Public TrendListResponse bytes do not establish scan identity.
// Metadata is a separate trusted input, never inferred from a request time.
const fields=['slug','rank','name','category','score','change','status','confidence_tier','reason','started']
const invalid=reason=>({result:'incomparable',reason})
export function readChart(bytes){
  if(typeof bytes!=='string'||new TextEncoder().encode(bytes).length>2*1024*1024)return invalid('size')
  let packet
  try{packet=JSON.parse(bytes)}catch{return invalid('json')}
  const rows=packet?.data
  if(!Array.isArray(rows)||rows.length>20)return invalid('roster')
  const seen=new Set(),chart=[]
  for(const [index,row] of rows.entries()){
    if(!row||row.rank!==index+1||!Number.isInteger(row.score)||row.score<0||row.score>100||
      fields.some(k=>k!=='rank'&&k!=='score'&&(typeof row[k]!=='string'||row[k].length>4096))||
      !row.slug.trim()||!row.name.trim()||seen.has(row.slug))return invalid('entry')
    seen.add(row.slug)
    chart.push(Object.fromEntries(fields.map(k=>[k,row[k]])))
  }
  return {chart}
}
export function inspectChart(bytes){
  const parsed=readChart(bytes)
  if(!parsed.chart)return parsed
  return {result:'incomparable',reason:'no matched generation',published:parsed.chart.length}
}
export function compareCharts(control,candidate,{now,maxAgeMs}={}){
  if(!Number.isSafeInteger(now)||now<0||!Number.isSafeInteger(maxAgeMs)||maxAgeMs<=0)return invalid('clock')
  for(const side of [control,candidate]){
    if(!side||typeof side.generation!=='string'||!side.generation.trim()||side.generation.length>128||
      !Number.isSafeInteger(side.cutoff)||side.cutoff<0||side.complete!==true)return invalid('metadata')
    if(side.cutoff>now||now-side.cutoff>maxAgeMs)return invalid('freshness')
  }
  if(control.generation!==candidate.generation||control.cutoff!==candidate.cutoff)return invalid('mixed')
  const left=readChart(control.bytes),right=readChart(candidate.bytes)
  if(!left.chart)return left
  if(!right.chart)return right
  const differences=[]
  for(const [i,row] of left.chart.entries()){
    if(!right.chart[i])break
    const changed=fields.filter(k=>row[k]!==right.chart[i][k])
    if(changed.length)differences.push({position:i+1,fields:changed})
  }
  const before=left.chart.length,after=right.chart.length
  return {result:before===after&&!differences.length?'published fields match':'difference',before,after,differences}
}
