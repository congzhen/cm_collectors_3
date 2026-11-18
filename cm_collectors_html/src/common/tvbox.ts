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

export function tvboxLocalAddressHint() {
  const host = location.hostname.toLowerCase().replace(/^\[|\]$/g, '')
  const local = host === 'localhost' || host.endsWith('.localhost') || /^127\./.test(host) || host === '::1' || host === '0.0.0.0' || host === '::'
  return local
    ? `电视端使用时，请将地址中的 ${location.hostname} 替换为运行本服务的电脑或 NAS 的局域网 IP，端口和路径保持不变。`
    : ''
}
