import request from './request'

// 合同管家 API client：模板与合同。字段定义在模板/合同详情里是结构化数组，
// 列表接口不携带正文大字段。

export type FieldType = 'text' | 'textarea' | 'number' | 'date' | 'select' | 'table'

// 表格列的类型：index=序号（自动生成）、number=数字、text=文本、select=下拉
export type TableColumnType = 'text' | 'number' | 'index' | 'select'

// 表格列可从产品库自动带入的属性
export type ProductSource = 'name' | 'spec' | 'manufacturer' | 'unit' | 'price' | 'remark'

export interface TableColumn {
  key: string
  label: string
  type: TableColumnType
  width?: string
  source?: ProductSource
  formula?: string
  options?: string[]
}

export interface TableOptions {
  header_bg?: string
  border_color?: string
  show_total?: boolean
  total_column?: string
  total_label?: string
  amount_upper?: boolean
}

export interface TemplateField {
  key: string
  label: string
  type: FieldType
  required: boolean
  placeholder?: string
  /** 默认文本：生成合同时自动带入，填写页可再改（与后端 default_value 对齐） */
  default_value?: string
  /** 客户档案带入映射（name/address/...）：填写页该字段旁出「选客户」 */
  customer?: string
  options?: string[]
  width?: 'full' | 'half'
  // 仅 type=table 时有意义
  columns?: TableColumn[]
  table?: TableOptions
}

// 产品库条目：录表格时选一下即可按列的 source 自动带入
export interface Product {
  id: number
  name: string
  spec: string
  manufacturer: string
  unit: string
  price: string
  remark: string
  created_at: string
  updated_at: string
}

export interface TemplateSummary {
  id: number
  name: string
  category: string
  description: string
  field_count: number
  contract_count: number
  created_at: string
  updated_at: string
}

export interface TemplateDetail extends TemplateSummary {
  content: string
  fields: TemplateField[]
}

export type ContractStatus = 'draft' | 'active' | 'archived'

export interface ContractSummary {
  id: number
  template_id: number
  template_name: string
  title: string
  status: ContractStatus
  remark: string
  sign_date: string | null
  created_at: string
  updated_at: string
}

export interface ContractDetail extends ContractSummary {
  content: string
  fields: TemplateField[]
  values: Record<string, string>
  rendered: string
}

export interface PageData<T> {
  items: T[]
  total: number
  page: number
  pageSize: number
}

export interface TemplatePayload {
  name: string
  category?: string
  description?: string
  content?: string
  fields?: TemplateField[]
}

// ---------- 模板 ----------

export function getTemplates(params: { page?: number; pageSize?: number; keyword?: string; category?: string } = {}) {
  return request.get('/api/contract/templates', { params })
}

export function getTemplate(id: number | string) {
  return request.get(`/api/contract/templates/${id}`)
}

export function createTemplate(payload: TemplatePayload) {
  return request.post('/api/contract/templates', payload)
}

export function updateTemplate(id: number | string, payload: TemplatePayload) {
  return request.put(`/api/contract/templates/${id}`, payload)
}

export function deleteTemplate(id: number) {
  return request.delete(`/api/contract/templates/${id}`)
}

export function duplicateTemplate(id: number) {
  return request.post(`/api/contract/templates/${id}/duplicate`)
}

// ---------- 合同 ----------

export function getContracts(params: { page?: number; pageSize?: number; keyword?: string; status?: string; template_id?: number } = {}) {
  return request.get('/api/contract/contracts', { params })
}

export function getContract(id: number | string) {
  return request.get(`/api/contract/contracts/${id}`)
}

export function createContract(payload: { template_id: number; title?: string; values?: Record<string, string> }) {
  return request.post('/api/contract/contracts', payload)
}

export function updateContract(id: number | string, payload: Partial<{
  title: string
  values: Record<string, string>
  status: ContractStatus
  remark: string
  sign_date: string
}>) {
  return request.put(`/api/contract/contracts/${id}`, payload)
}

export function deleteContract(id: number) {
  return request.delete(`/api/contract/contracts/${id}`)
}

export function duplicateContract(id: number) {
  return request.post(`/api/contract/contracts/${id}/duplicate`)
}

// ---------- 产品库 ----------

export function getProducts(params: { page?: number; pageSize?: number; keyword?: string } = {}) {
  return request.get('/api/contract/products', { params })
}

export interface ProductPayload {
  name: string
  spec?: string
  manufacturer?: string
  unit?: string
  price?: string
  remark?: string
}

export function createProduct(payload: ProductPayload) {
  return request.post('/api/contract/products', payload)
}

export function updateProduct(id: number | string, payload: ProductPayload) {
  return request.put(`/api/contract/products/${id}`, payload)
}

export function deleteProduct(id: number) {
  return request.delete(`/api/contract/products/${id}`)
}

// ---------- 客户档案（买卖双方公司信息，填写合同时一键带入） ----------

export interface Customer {
  id: number
  name: string
  address: string
  legal_person: string
  contact: string
  phone: string
  tax_no: string
  bank_account: string
  bank: string
  remark: string
  created_at: string
  updated_at: string
}

export interface CustomerPayload {
  name: string
  address?: string
  legal_person?: string
  contact?: string
  phone?: string
  tax_no?: string
  bank_account?: string
  bank?: string
  remark?: string
}

export function getCustomers(params: { page?: number; pageSize?: number; keyword?: string } = {}) {
  return request.get('/api/contract/customers', { params })
}

export function createCustomer(payload: CustomerPayload) {
  return request.post('/api/contract/customers', payload)
}

export function updateCustomer(id: number | string, payload: CustomerPayload) {
  return request.put(`/api/contract/customers/${id}`, payload)
}

export function deleteCustomer(id: number) {
  return request.delete(`/api/contract/customers/${id}`)
}

// ---------- docx 模板导入 ----------

export function importDocxTemplate(file: File) {
  const form = new FormData()
  form.append('file', file)
  return request.post('/api/contract/templates/import-docx', form)
}

// ---------- 合同导出 docx ----------

// 导出 Word：走 blob 请求，下载要带鉴权头，普通 <a href> 会 401。
export function exportContractDocx(id: number | string) {
  return request.get<Blob>(`/api/contract/contracts/${id}/docx`, { responseType: 'blob' })
}

export const CONTRACT_STATUS_LABELS: Record<ContractStatus, string> = {
  draft: '草稿',
  active: '生效',
  archived: '归档',
}

export const FIELD_TYPE_LABELS: Record<FieldType, string> = {
  text: '单行文本',
  textarea: '多行文本',
  number: '数字',
  date: '日期',
  select: '下拉选择',
  table: '表格',
}

// ---------- 合同档案（已签合同录入 + 签署扫描件） ----------

export type ArchiveStatus = 'active' | 'completed' | 'terminated'

export interface ArchiveSummary {
  id: number
  title: string
  number: string
  category: string
  counterparty: string
  amount_cents: number | null
  sign_date: string | null
  expire_date: string | null
  status: ArchiveStatus
  remark: string
  source_contract_id: number | null
  file_count: number
  created_at: string
  updated_at: string
}

export interface ArchiveFile {
  id: number
  name: string
  mime_type: string
  size: number
  created_at: string
}

export interface ArchiveDetail extends ArchiveSummary {
  files: ArchiveFile[]
}

export interface ArchivePayload {
  title: string
  number?: string
  category?: string
  counterparty?: string
  amount_cents?: number | null
  sign_date?: string | null
  expire_date?: string | null
  status?: ArchiveStatus
  remark?: string
  source_contract_id?: number | null
}

export const ARCHIVE_STATUS_LABELS: Record<ArchiveStatus, string> = {
  active: '履行中',
  completed: '已完成',
  terminated: '已终止',
}

export function getArchives(params: { page?: number; pageSize?: number; keyword?: string; status?: string } = {}) {
  return request.get('/api/contract/archives', { params })
}

export function getArchive(id: number | string) {
  return request.get(`/api/contract/archives/${id}`)
}

export function createArchive(payload: ArchivePayload) {
  return request.post('/api/contract/archives', payload)
}

export function updateArchive(id: number | string, payload: ArchivePayload) {
  return request.put(`/api/contract/archives/${id}`, payload)
}

export function deleteArchive(id: number | string) {
  return request.delete(`/api/contract/archives/${id}`)
}

export function uploadArchiveFile(id: number | string, file: File) {
  const form = new FormData()
  form.append('file', file)
  return request.post(`/api/contract/archives/${id}/files`, form, { timeout: 120000 })
}

export function deleteArchiveFile(id: number | string, fileId: number | string) {
  return request.delete(`/api/contract/archives/${id}/files/${fileId}`)
}

export function fetchArchiveFile(id: number | string, fileId: number | string, download = false) {
  return request.get(`/api/contract/archives/${id}/files/${fileId}`, {
    params: download ? { download: 1 } : undefined,
    responseType: 'blob',
    timeout: 120000,
  })
}
