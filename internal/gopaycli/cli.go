// Package gopaycli implements the operator-facing GoPay command line.
package gopaycli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/huiju"
	"github.com/go-pay/gopay/internal/paywire"
	"github.com/go-pay/gopay/yeepay"
)

type cli struct {
	ctx context.Context
	out io.Writer
	err io.Writer
}

type commandResult struct {
	Command    string            `json:"command"`
	Provider   string            `json:"provider"`
	Mode       string            `json:"mode"`
	Live       bool              `json:"live"`
	MerchantNo string            `json:"merchantNo,omitempty"`
	OrderNo    string            `json:"orderNo,omitempty"`
	RequestNo  string            `json:"requestNo,omitempty"`
	Amount     string            `json:"amount,omitempty"`
	Product    string            `json:"product,omitempty"`
	Status     string            `json:"status,omitempty"`
	ReturnCode string            `json:"returnCode,omitempty"`
	Accepted   bool              `json:"accepted"`
	Unknown    bool              `json:"unknown"`
	Evidence   map[string]string `json:"evidence,omitempty"`
}

type payoutOptions struct {
	merchantNo          string
	parentMerchantNo    string
	requestNo           string
	amount              string
	receiveType         string
	receiverAccountNo   string
	receiverAccountName string
	bankAccountType     string
	receiverBankCode    string
	branchBankCode      string
	notifyURL           string
	appKey              string
	merchantPrivateFile string
	platformPublicFile  string
	serverRoot          string
	live                bool
	confirm             string
	timeout             time.Duration
}

type aggregateOptions struct {
	merchantNo      string
	apiKeyFile      string
	apiKeyEnv       string
	serverRoot      string
	orderNo         string
	amount          string
	product         string
	productName     string
	productDesc     string
	notifyURL       string
	tradeMerchantNo string
	live            bool
	confirm         string
	timeout         time.Duration
}

// Run executes one CLI invocation. It writes only JSON to out on success.
func Run(ctx context.Context, args []string, out, errOut io.Writer) error {
	if ctx == nil {
		return errors.New("context is required")
	}
	if out == nil {
		return errors.New("output is required")
	}
	if errOut == nil {
		errOut = io.Discard
	}
	c := &cli{ctx: ctx, out: out, err: errOut}
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "help", "-h", "--help":
		return c.writeHelp()
	case "version":
		return c.writeJSON(map[string]string{"version": gopay.Version})
	case "yeepay":
		return c.runYeepay(args[1:])
	case "huiju":
		return c.runHuiju(args[1:])
	case "huifu":
		return c.runHuifu(args[1:])
	case "shouxinyi":
		return c.runShouxinyi(args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func (c *cli) runYeepay(args []string) error {
	if len(args) == 0 {
		return errors.New("yeepay requires payout-submit, payout-query, or payout-validate")
	}
	switch args[0] {
	case "payout-validate":
		return c.yeepayPayout(args[1:], false, false)
	case "payout-submit":
		return c.yeepayPayout(args[1:], true, false)
	case "payout-query":
		return c.yeepayPayout(args[1:], false, true)
	default:
		return fmt.Errorf("unknown yeepay command %q", args[0])
	}
}

func (c *cli) runHuiju(args []string) error {
	if len(args) == 0 {
		return errors.New("huiju requires aggregate-query or aggregate-prepay")
	}
	switch args[0] {
	case "aggregate-query":
		return c.huijuAggregate(args[1:], false)
	case "aggregate-prepay":
		return c.huijuAggregate(args[1:], true)
	case "remit-submit":
		return c.huijuRemit(args[1:], true)
	case "remit-query":
		return c.huijuRemit(args[1:], false)
	default:
		return fmt.Errorf("unknown huiju command %q", args[0])
	}
}

func (c *cli) yeepayPayout(args []string, submit, query bool) error {
	var opt payoutOptions
	flags := flag.NewFlagSet("gopay yeepay", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opt.merchantNo, "merchant-no", "", "merchant number")
	flags.StringVar(&opt.parentMerchantNo, "parent-merchant-no", "", "parent merchant number")
	flags.StringVar(&opt.requestNo, "request-no", "", "immutable provider request number")
	flags.StringVar(&opt.amount, "amount", "", "amount in yuan with two decimals")
	flags.StringVar(&opt.receiveType, "receive-type", "REAL_TIME", "provider receive type")
	flags.StringVar(&opt.receiverAccountNo, "receiver-account-no", "", "receiver account")
	flags.StringVar(&opt.receiverAccountName, "receiver-account-name", "", "receiver name")
	flags.StringVar(&opt.bankAccountType, "bank-account-type", "", "bank account type")
	flags.StringVar(&opt.receiverBankCode, "receiver-bank-code", "", "receiver bank code")
	flags.StringVar(&opt.branchBankCode, "branch-bank-code", "", "branch bank code")
	flags.StringVar(&opt.notifyURL, "notify-url", "", "HTTPS notification URL")
	flags.StringVar(&opt.appKey, "app-key", "", "YOP app key")
	flags.StringVar(&opt.merchantPrivateFile, "merchant-private-key-file", "", "merchant RSA private key file")
	flags.StringVar(&opt.platformPublicFile, "platform-public-key-file", "", "YOP platform RSA public key file")
	flags.StringVar(&opt.serverRoot, "server-root", "", "YOP server root")
	flags.BoolVar(&opt.live, "live", false, "allow one real network operation")
	flags.StringVar(&opt.confirm, "confirm", "", "must equal LIVE for a financial submit")
	flags.DurationVar(&opt.timeout, "timeout", 30*time.Second, "operation timeout")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if opt.merchantNo == "" || opt.requestNo == "" {
		return errors.New("--merchant-no and --request-no are required")
	}
	if opt.timeout <= 0 || opt.timeout > 5*time.Minute {
		return errors.New("--timeout must be between 1s and 5m")
	}
	if query {
		if !opt.live {
			return c.writeJSON(commandResult{Command: "yeepay payout-query", Provider: "yeepay", Mode: "dry-run", RequestNo: opt.requestNo})
		}
		return c.executeYeepayQuery(opt)
	}
	params := map[string]string{
		"requestNo": opt.requestNo, "orderAmount": opt.amount, "receiveType": opt.receiveType,
		"receiverAccountNo": opt.receiverAccountNo, "receiverAccountName": opt.receiverAccountName,
		"bankAccountType": opt.bankAccountType, "receiverBankCode": opt.receiverBankCode,
		"branchBankCode": opt.branchBankCode, "notifyUrl": opt.notifyURL,
	}
	if err := yeepay.ValidatePayoutParams(opt.merchantNo, opt.parentMerchantNo, params); err != nil {
		return fmt.Errorf("payout validation failed: %w", err)
	}
	if !submit || !opt.live {
		command := "yeepay payout-validate"
		if submit {
			command = "yeepay payout-submit"
		}
		return c.writeJSON(commandResult{Command: command, Provider: "yeepay", Mode: "dry-run", MerchantNo: opt.merchantNo, RequestNo: opt.requestNo, Amount: opt.amount, Accepted: true})
	}
	if opt.confirm != "LIVE" {
		return errors.New("real payout requires --live --confirm LIVE")
	}
	return c.executeYeepayPayout(opt, params)
}

func (c *cli) executeYeepayPayout(opt payoutOptions, params map[string]string) error {
	privateKey, err := readSecretFile(opt.merchantPrivateFile, "GOPAY_YEEPAY_MERCHANT_PRIVATE_KEY")
	if err != nil {
		return err
	}
	platformKey, err := readSecretFile(opt.platformPublicFile, "GOPAY_YEEPAY_PLATFORM_PUBLIC_KEY")
	if err != nil {
		return err
	}
	if opt.appKey == "" {
		opt.appKey = os.Getenv("GOPAY_YEEPAY_APP_KEY")
	}
	if opt.appKey == "" {
		return errors.New("--app-key or GOPAY_YEEPAY_APP_KEY is required")
	}
	client, err := yeepay.NewClient(opt.appKey, opt.merchantNo, opt.parentMerchantNo, privateKey, platformKey, opt.serverRoot)
	if err != nil {
		return fmt.Errorf("create yeepay client: %w", err)
	}
	ctx, cancel := context.WithTimeout(c.ctx, opt.timeout)
	defer cancel()
	raw, err := client.CreatePayoutContext(ctx, params)
	if err != nil {
		return c.reportOperationError(commandResult{Command: "yeepay payout-submit", Provider: "yeepay", Mode: "live", Live: true, MerchantNo: opt.merchantNo, RequestNo: opt.requestNo, Amount: opt.amount}, fmt.Errorf("yeepay payout result is not confirmed: %w", err))
	}
	var payout yeepay.PayoutResult
	if err := json.Unmarshal(raw, &payout); err != nil {
		return errors.New("yeepay payout response was not a supported JSON object")
	}
	return c.writeJSON(commandResult{Command: "yeepay payout-submit", Provider: "yeepay", Mode: "live", Live: true, MerchantNo: opt.merchantNo, RequestNo: opt.requestNo, Amount: opt.amount, Status: payout.Status, ReturnCode: payout.ReturnCode, Accepted: payout.ReturnCode == "UA00000"})
}

func (c *cli) executeYeepayQuery(opt payoutOptions) error {
	privateKey, err := readSecretFile(opt.merchantPrivateFile, "GOPAY_YEEPAY_MERCHANT_PRIVATE_KEY")
	if err != nil {
		return err
	}
	platformKey, err := readSecretFile(opt.platformPublicFile, "GOPAY_YEEPAY_PLATFORM_PUBLIC_KEY")
	if err != nil {
		return err
	}
	if opt.appKey == "" {
		opt.appKey = os.Getenv("GOPAY_YEEPAY_APP_KEY")
	}
	if opt.appKey == "" {
		return errors.New("--app-key or GOPAY_YEEPAY_APP_KEY is required")
	}
	client, err := yeepay.NewClient(opt.appKey, opt.merchantNo, opt.parentMerchantNo, privateKey, platformKey, opt.serverRoot)
	if err != nil {
		return fmt.Errorf("create yeepay client: %w", err)
	}
	ctx, cancel := context.WithTimeout(c.ctx, opt.timeout)
	defer cancel()
	raw, err := client.QueryPayoutContext(ctx, opt.requestNo)
	if err != nil {
		return c.reportOperationError(commandResult{Command: "yeepay payout-query", Provider: "yeepay", Mode: "live", Live: true, MerchantNo: opt.merchantNo, RequestNo: opt.requestNo}, fmt.Errorf("yeepay payout query is not confirmed: %w", err))
	}
	var payout yeepay.PayoutResult
	if err := json.Unmarshal(raw, &payout); err != nil {
		return errors.New("yeepay payout query response was not a supported JSON object")
	}
	return c.writeJSON(commandResult{Command: "yeepay payout-query", Provider: "yeepay", Mode: "live", Live: true, MerchantNo: opt.merchantNo, RequestNo: opt.requestNo, Amount: payout.OrderAmount.String(), Status: payout.Status, ReturnCode: payout.ReturnCode, Accepted: payout.Status == "SUCCESS" && !payout.IsReversed})
}

func (c *cli) huijuAggregate(args []string, prepay bool) error {
	var opt aggregateOptions
	flags := flag.NewFlagSet("gopay huiju", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opt.merchantNo, "merchant-no", "", "merchant number")
	flags.StringVar(&opt.apiKeyFile, "api-key-file", "", "merchant API key file")
	flags.StringVar(&opt.apiKeyEnv, "api-key-env", "GOPAY_HUIJU_API_KEY", "environment variable containing API key")
	flags.StringVar(&opt.serverRoot, "server-root", "", "tradeRt origin")
	flags.StringVar(&opt.orderNo, "order-no", "", "immutable merchant order number")
	flags.StringVar(&opt.amount, "amount", "", "amount in yuan with two decimals")
	flags.StringVar(&opt.product, "product", "WEIXIN_NATIVE", "trade product code")
	flags.StringVar(&opt.productName, "product-name", "", "product name")
	flags.StringVar(&opt.productDesc, "product-desc", "", "product description")
	flags.StringVar(&opt.notifyURL, "notify-url", "", "HTTPS notification URL")
	flags.StringVar(&opt.tradeMerchantNo, "trade-merchant-no", "", "registered sub-merchant number")
	flags.BoolVar(&opt.live, "live", false, "allow one real network operation")
	flags.StringVar(&opt.confirm, "confirm", "", "must equal LIVE for a payment submit")
	flags.DurationVar(&opt.timeout, "timeout", 30*time.Second, "operation timeout")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if opt.merchantNo == "" || opt.orderNo == "" {
		return errors.New("--merchant-no and --order-no are required")
	}
	if opt.timeout <= 0 || opt.timeout > 5*time.Minute {
		return errors.New("--timeout must be between 1s and 5m")
	}
	if !prepay {
		if !opt.live {
			return c.writeJSON(commandResult{Command: "huiju aggregate-query", Provider: "huiju", Mode: "dry-run", MerchantNo: opt.merchantNo, OrderNo: opt.orderNo})
		}
		key, err := readSecretFile(opt.apiKeyFile, opt.apiKeyEnv)
		if err != nil {
			return err
		}
		client, err := newHuijuClient(opt, key)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(c.ctx, opt.timeout)
		defer cancel()
		evidence, err := client.AggregateQuery(ctx, opt.orderNo)
		if err != nil {
			return c.reportOperationError(commandResult{Command: "huiju aggregate-query", Provider: "huiju", Mode: "live", Live: true, MerchantNo: opt.merchantNo, OrderNo: opt.orderNo}, fmt.Errorf("huiju aggregate query is not confirmed: %w", err))
		}
		return c.writeJSON(commandResult{Command: "huiju aggregate-query", Provider: "huiju", Mode: "live", Live: true, MerchantNo: opt.merchantNo, OrderNo: opt.orderNo, Amount: evidence["r3_Amount"], Status: evidence["ra_Status"], ReturnCode: evidence["rb_Code"], Accepted: evidence["ra_Status"] == "100" && evidence["rb_Code"] == "100", Evidence: selectEvidence(evidence, "r0_Version", "r5_TrxNo", "r6_BankTrxNo", "r8_FrpCode", "ra_Status", "rb_Code")})
	}
	if opt.amount == "" || opt.productName == "" || opt.productDesc == "" || opt.tradeMerchantNo == "" {
		return errors.New("aggregate-prepay requires --amount, --product-name, --product-desc, and --trade-merchant-no")
	}
	body := huiju.BodyMap{"p2_OrderNo": opt.orderNo, "p3_Amount": opt.amount, "p4_Cur": "1", "p5_ProductName": opt.productName, "p6_ProductDesc": opt.productDesc, "p9_NotifyUrl": opt.notifyURL, "q1_FrpCode": opt.product, "qa_TradeMerchantNo": opt.tradeMerchantNo}
	if err := huiju.ValidateAggregatePrepay(opt.merchantNo, body); err != nil {
		return fmt.Errorf("aggregate prepay validation failed: %w", err)
	}
	if !opt.live {
		return c.writeJSON(commandResult{Command: "huiju aggregate-prepay", Provider: "huiju", Mode: "dry-run", MerchantNo: opt.merchantNo, OrderNo: opt.orderNo, Amount: opt.amount, Product: opt.product, Accepted: true})
	}
	if opt.confirm != "LIVE" {
		return errors.New("real aggregate prepay requires --live --confirm LIVE")
	}
	key, err := readSecretFile(opt.apiKeyFile, opt.apiKeyEnv)
	if err != nil {
		return err
	}
	client, err := newHuijuClient(opt, key)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(c.ctx, opt.timeout)
	defer cancel()
	evidence, err := client.AggregatePrepay(ctx, body)
	if err != nil {
		return c.reportOperationError(commandResult{Command: "huiju aggregate-prepay", Provider: "huiju", Mode: "live", Live: true, MerchantNo: opt.merchantNo, OrderNo: opt.orderNo, Amount: opt.amount, Product: opt.product}, fmt.Errorf("huiju aggregate prepay is not confirmed: %w", err))
	}
	return c.writeJSON(commandResult{Command: "huiju aggregate-prepay", Provider: "huiju", Mode: "live", Live: true, MerchantNo: opt.merchantNo, OrderNo: opt.orderNo, Amount: opt.amount, Product: opt.product, Status: evidence["ra_Code"], ReturnCode: evidence["ra_Code"], Accepted: evidence["ra_Code"] == "100", Evidence: selectEvidence(evidence, "r0_Version", "r6_FrpCode", "r7_TrxNo", "ra_Code")})
}

func newHuijuClient(opt aggregateOptions, key string) (*huiju.JoinClient, error) {
	security, err := huiju.NewAggregateMD5(key)
	if err != nil {
		return nil, fmt.Errorf("create huiju signing profile: %w", err)
	}
	client, err := huiju.NewAggregateClient(opt.merchantNo, security, nil)
	if err != nil {
		return nil, fmt.Errorf("create huiju client: %w", err)
	}
	if opt.serverRoot != "" {
		client.BaseURL = opt.serverRoot
	}
	return client, nil
}

func readSecretFile(file, envName string) (string, error) {
	if file != "" {
		value, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("read secret file: %w", err)
		}
		if strings.TrimSpace(string(value)) == "" {
			return "", errors.New("secret file is empty")
		}
		return strings.TrimSpace(string(value)), nil
	}
	if envName != "" {
		if value := os.Getenv(envName); value != "" {
			return strings.TrimSpace(value), nil
		}
	}
	return "", errors.New("secret source is required")
}

func selectEvidence(input map[string]string, keys ...string) map[string]string {
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value := input[key]; value != "" {
			out[key] = value
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (c *cli) writeHelp() error {
	_, err := fmt.Fprintln(c.out, `{"name":"gopay","commands":["version","yeepay payout-validate","yeepay payout-submit","yeepay payout-query","huiju aggregate-query","huiju aggregate-prepay","huiju remit-submit","huiju remit-query","huifu request","shouxinyi transfer-submit","shouxinyi transfer-query"],"safety":"network and financial commands are dry-run by default; live submits require --live --confirm LIVE"}`)
	return err
}

func (c *cli) writeJSON(value any) error {
	encoder := json.NewEncoder(c.out)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

func (c *cli) reportOperationError(result commandResult, err error) error {
	result.Unknown = errors.Is(err, paywire.ErrTransport) || errors.Is(err, context.DeadlineExceeded)
	if writeErr := c.writeJSON(result); writeErr != nil {
		return errors.Join(err, writeErr)
	}
	return err
}

func usageError() error {
	return errors.New("command is required, use version or help")
}
