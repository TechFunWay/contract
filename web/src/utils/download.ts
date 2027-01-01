// 浏览器端保存 Blob 为文件：合同导出 docx 等下载场景共用的最小实现。
//
// 用 <a download> 触发下载（移动端与内置 WebView 都支持），并延迟释放 object URL——
// 部分浏览器在点击瞬间就回收，会导致下载直接失败。
export function saveBlob(blob: Blob, fileName: string) {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = fileName
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}

// docx 文件名：去掉各平台不允许的字符，空标题兜底成「合同」。
export function docxFileName(title: string): string {
  const cleaned = (title || '').replace(/[\\/:*?"<>|\r\n\t]/g, '').trim()
  return `${cleaned || '合同'}.docx`
}

// blob 请求失败时响应体也是 Blob，读不出后端的 message 就退回兜底文案。
export async function blobErrorMessage(err: any, fallback: string): Promise<string> {
  const data = err?.response?.data
  if (data instanceof Blob) {
    try {
      const parsed = JSON.parse(await data.text())
      if (parsed?.message) {
        return parsed.message
      }
    } catch {}
  }
  return data?.message || fallback
}
