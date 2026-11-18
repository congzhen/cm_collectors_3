// Production uses the externally visible origin (including reverse-proxy ports).
// Vite development uses the backend listening port returned by management API.
export function tvboxBaseURL(serverPort?:number) {
  const url=new URL('/api/tvbox/home', location.origin)
  if(import.meta.env.DEV && serverPort && serverPort > 0) { url.port=String(serverPort); url.protocol='http:' }
  return url.toString()
}

export function tvboxSubscriptionURL(token:string, serverPort?:number) {
  return tvboxBaseURL(serverPort).replace(/\/home$/, '/') + encodeURIComponent(token)
}
