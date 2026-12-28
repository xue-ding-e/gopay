package huiju

// ProductCodeDailyOrder is the 7x24 settlement-account remit product.
const ProductCodeDailyOrder = "BANK_PAY_DAILY_ORDER"

// ProductCodeMatEndowmentOrder is the remit product using the receiving-account balance.
const ProductCodeMatEndowmentOrder = "BANK_PAY_MAT_ENDOWMENT_ORDER"

// O朝夕付 is kept for compatibility with the original SDK naming.
const (
	O朝夕付 = ProductCodeDailyOrder
)

// 账户类型
const (
	O对私账户 = 201
	O对公账户 = 204
)

// 币种类型
const (
	O人民币 = 201
	O美元  = 202
)

// 是否复核
const (
	O复核  = 201
	O不复核 = 202
)

// 代付用途类型
const (
	O工资资金 = 201
	O活动经费 = 202
	O养老金  = 203
	O货款   = 204
	O劳务费  = 205
	O保险理财 = 206
	O资金下发 = 207
	O营业退款 = 208
	O其他   = 209
	O退回款项 = 210
	O消费款项 = 211
)
