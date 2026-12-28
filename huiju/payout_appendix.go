package huiju

// ProductCodeDailyOrder is the 7x24 settlement-account remit product.
const ProductCodeDailyOrder = "BANK_PAY_DAILY_ORDER"

// ProductCodeMatEndowmentOrder is the remit product using the receiving-account balance.
const ProductCodeMatEndowmentOrder = "BANK_PAY_MAT_ENDOWMENT_ORDER"

const (
	AccountTypePrivate   = 201
	AccountTypeCorporate = 204
	CurrencyCNY          = 201
	CurrencyUSD          = 202
	ReviewRequired       = 201
	ReviewNotRequired    = 202

	RemitUseSalaryBonus      = 201
	RemitUseActivityExpense  = 202
	RemitUsePension          = 203
	RemitUseGoodsPayment     = 204
	RemitUseLaborFee         = 205
	RemitUseInsurance        = 206
	RemitUseFundDistribution = 207
	RemitUseOperatingFunds   = 208
	RemitUseOther            = 209
	RemitUseReturn           = 210
	RemitUseConsumption      = 211
)

// O朝夕付 is kept for compatibility with the original SDK naming.
const (
	O朝夕付 = ProductCodeDailyOrder
)

// 账户类型
const (
	O对私账户 = AccountTypePrivate
	O对公账户 = AccountTypeCorporate
)

// 币种类型
const (
	O人民币 = CurrencyCNY
	O美元  = CurrencyUSD
)

// 是否复核
const (
	O复核  = ReviewRequired
	O不复核 = ReviewNotRequired
)

// 代付用途类型
const (
	O工资资金 = RemitUseSalaryBonus
	O活动经费 = RemitUseActivityExpense
	O养老金  = RemitUsePension
	O货款   = RemitUseGoodsPayment
	O劳务费  = RemitUseLaborFee
	O保险理财 = RemitUseInsurance
	O资金下发 = RemitUseFundDistribution
	O营业退款 = RemitUseOperatingFunds
	O其他   = RemitUseOther
	O退回款项 = RemitUseReturn
	O消费款项 = RemitUseConsumption
)
