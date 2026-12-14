// Inject the transport explicitly. No production call site in the offline preview.
export function singleRead(request){
  let consumed=false
  return async function read(){
    if(consumed)throw Error('Already requested')
    consumed=true
    const controller=new AbortController()
    const timer=setTimeout(()=>controller.abort(),8000)
    try{
      const response=await request('https://trendinary.com/api/v1/trends',{
        method:'GET',credentials:'omit',cache:'no-store',redirect:'error',
        referrerPolicy:'no-referrer',mode:'cors',signal:controller.signal
      })
      const limit=2097152
      if(response.status!==200||!/^application\/json(?:\s*;|$)/i.test(response.headers.get('content-type')||'')||
        Number(response.headers.get('content-length'))>limit)throw Error('Unavailable')
      const reader=response.body.getReader(),decoder=new TextDecoder('utf-8',{fatal:true})
      let size=0,bytes=''
      while(true){
        const {done,value}=await reader.read()
        if(done)break
        size+=value.byteLength
        if(size>limit)throw Error('Oversized chart')
        bytes+=decoder.decode(value,{stream:true})
      }
      return {bytes:bytes+decoder.decode()}
    }finally{
      clearTimeout(timer)
      controller.abort()
    }
  }
}
