package contract

// salesTemplateContent 产品销售合同示例正文：卖方/买方信息 + 产品清单表格
// + 付款与交付条款。表格用 div.ct-table 占位（块级元素，表格不能塞在段落里）。
const salesTemplateContent = `<h1 style="text-align: center">产品销售合同</h1>
<p style="text-align: center">合同编号：<span class="ct-field" data-field="contract_no" contenteditable="false">【合同编号】</span>　　签约地点：<span class="ct-field" data-field="sign_place" contenteditable="false">【签约地点】</span></p>
<h3>一、买卖双方</h3>
<table>
<tbody>
<tr>
<td>卖方（供方）：<span class="ct-field" data-field="seller_name" contenteditable="false">【卖方名称】</span><br>地址：<span class="ct-field" data-field="seller_address" contenteditable="false">【卖方地址】</span><br>联系人及联系方式：<span class="ct-field" data-field="seller_contact" contenteditable="false">【卖方联系人及联系方式】</span></td>
<td>买方（需方）：<span class="ct-field" data-field="buyer_name" contenteditable="false">【买方名称】</span><br>地址：<span class="ct-field" data-field="buyer_address" contenteditable="false">【买方地址】</span><br>联系人及联系方式：<span class="ct-field" data-field="buyer_contact" contenteditable="false">【买方联系人及联系方式】</span></td>
</tr>
</tbody>
</table>
<h3>二、产品清单</h3>
<p>买方同意向卖方采购以下产品（货物注册/备案信息详见附件）：</p>
<div class="ct-table" data-field="products" contenteditable="false">【产品清单】</div>
<h3>三、付款方式</h3>
<p>合同签订盖章后生效，买方应于 <span class="ct-field" data-field="pay_days" contenteditable="false">【付款工作日数】</span> 个工作日内向卖方支付上述货款的总金额，卖方即组织货物交付工作。</p>
<h3>四、货物交付</h3>
<p>1、交付日期：买方按约定支付相应款项后，卖方于 <span class="ct-field" data-field="delivery_days" contenteditable="false">【交付工作日数】</span> 个工作日内交付货物。</p>
<p>2、交付方式：卖方以代办托运方式交付货物，包含但不限于德邦、顺丰、中铁快运等物流形式。</p>
<p>3、验收标准：买方收到货物时，经检查货物确无破损并清点货物与清单相符后，需在卖方出具的单据上签收（物流单据签收具有同等效力）。</p>
<h3>五、保修条款</h3>
<p>凡符合《产品说明书》或《设备保修卡》约定的保修条件的，保修期限自《设备保修卡》注明的装机日期之日起算，主机的保修期限为 <span class="ct-field" data-field="warranty_months" contenteditable="false">【保修月数】</span> 个月。保修期满，卖方提供收费维修，双方另行签署合同。</p>
<h3>六、发票类型</h3>
<p><span class="ct-field" data-field="invoice_type" contenteditable="false">【发票类型】</span></p>
<h3>七、其他约定</h3>
<p><span class="ct-field" data-field="extra_terms" contenteditable="false">【补充条款】</span></p>
<p>本合同一式两份，买卖双方各执一份，自双方签字（盖章）之日起生效。</p>`

// salesTemplateFields 产品销售合同示例的字段定义，与正文占位符一一对应。
// products 是表格字段：9 列，source 指向产品库属性（选产品即可自动带入），
// c8 是计算列（数量×单价），合计行按 c8 求和并输出金额大写。
var salesTemplateFields = []Field{
	{Key: "contract_no", Label: "合同编号", Type: "text", Width: "half"},
	{Key: "sign_place", Label: "签约地点", Type: "text", Width: "half"},
	{Key: "seller_name", Label: "卖方名称", Type: "text", Required: true, Width: "half"},
	{Key: "seller_address", Label: "卖方地址", Type: "text", Width: "half"},
	{Key: "seller_contact", Label: "卖方联系人及联系方式", Type: "text", Width: "half"},
	{Key: "buyer_name", Label: "买方名称", Type: "text", Required: true, Width: "half"},
	{Key: "buyer_address", Label: "买方地址", Type: "text", Width: "half"},
	{Key: "buyer_contact", Label: "买方联系人及联系方式", Type: "text", Width: "half"},
	{
		Key:      "products",
		Label:    "产品清单",
		Type:     "table",
		Required: true,
		Width:    "full",
		Columns: []Column{
			{Key: "c1", Label: "序号", Type: "index", Width: "6%"},
			{Key: "c2", Label: "产品名称", Type: "text", Source: "name", Width: "16%"},
			{Key: "c3", Label: "规格型号", Type: "text", Source: "spec", Width: "14%"},
			{Key: "c4", Label: "生产厂家", Type: "text", Source: "manufacturer", Width: "14%"},
			{Key: "c5", Label: "单位", Type: "text", Source: "unit", Width: "7%"},
			{Key: "c6", Label: "数量", Type: "number", Width: "8%"},
			{Key: "c7", Label: "单价（元）", Type: "number", Source: "price", Width: "11%"},
			{Key: "c8", Label: "总金额（元）", Type: "number", Formula: "c6*c7", Width: "13%"},
			{Key: "c9", Label: "备注/配置", Type: "text", Source: "remark", Width: "11%"},
		},
		Table: &TableOptions{
			HeaderBg:    "#e8eef7",
			BorderColor: "#94a3b8",
			ShowTotal:   true,
			TotalColumn: "c8",
			TotalLabel:  "合计",
			AmountUpper: true,
		},
	},
	{Key: "pay_days", Label: "付款工作日数", Type: "number", Width: "half"},
	{Key: "delivery_days", Label: "交付工作日数", Type: "number", Width: "half"},
	{Key: "warranty_months", Label: "保修月数", Type: "number", Width: "half"},
	{Key: "invoice_type", Label: "发票类型", Type: "select", Options: []string{"普票", "专票"}, Width: "half"},
	{Key: "extra_terms", Label: "补充条款", Type: "textarea", Width: "full"},
}
