package gopaycli

// 只输出经过校验的账户类型、状态和金额。余额与可用余额分开，缺失值不补零。
type balanceEvidence struct {
	Time      string `json:"time,omitempty"`
	Type      string `json:"type,omitempty"`
	Status    string `json:"status,omitempty"`
	Currency  string `json:"currency,omitempty"`
	Unit      string `json:"unit,omitempty"`
	Amount    string `json:"amount,omitempty"`
	Total     string `json:"totalAmount,omitempty"`
	Available string `json:"availableAmount,omitempty"`
	Frozen    string `json:"frozenAmount,omitempty"`
	Current   string `json:"currentAmount,omitempty"`
	Used      string `json:"usedAmount,omitempty"`
}
