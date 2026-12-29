package gopaycli

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-pay/gopay/huifu"
	"github.com/go-pay/gopay/internal/paywire"
	"github.com/go-pay/gopay/shouxinyi"
)

type huifuOptions struct {
	operation           string
	path                string
	requestFile         string
	productID           string
	sysID               string
	merchantPrivateFile string
	platformPublicFile  string
	baseURL             string
	live                bool
	confirm             string
	timeout             time.Duration
}

type shouxinyiOptions struct {
	merchantID          string
	partnerID           string
	requestID           string
	amount              string
	currency            string
	notifyURL           string
	payeeName           string
	bankCardNum         string
	bankName            string
	branchBankName      string
	merchantPrivateFile string
	platformPublicFile  string
	baseURL             string
	live                bool
	confirm             string
	timeout             time.Duration
}

func (c *cli) runHuifu(args []string) error {
	if len(args) == 0 || args[0] != "request" {
		return errors.New("huifu requires request")
	}
	var opt huifuOptions
	flags := flag.NewFlagSet("gopay huifu request", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opt.operation, "operation", "query", "query, submit, refund, or close")
	flags.StringVar(&opt.path, "path", "", "Huifu API path")
	flags.StringVar(&opt.requestFile, "request-file", "", "JSON request object file")
	flags.StringVar(&opt.productID, "product-id", "", "Huifu product ID")
	flags.StringVar(&opt.sysID, "sys-id", "", "Huifu merchant ID")
	flags.StringVar(&opt.merchantPrivateFile, "merchant-private-key-file", "", "merchant RSA private key file")
	flags.StringVar(&opt.platformPublicFile, "platform-public-key-file", "", "Huifu RSA public key file")
	flags.StringVar(&opt.baseURL, "base-url", "", "Huifu gateway origin")
	flags.BoolVar(&opt.live, "live", false, "allow one real network operation")
	flags.StringVar(&opt.confirm, "confirm", "", "must equal LIVE for a financial operation")
	flags.DurationVar(&opt.timeout, "timeout", 30*time.Second, "operation timeout")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if opt.operation != "query" && opt.operation != "submit" && opt.operation != "refund" && opt.operation != "close" {
		return errors.New("--operation must be query, submit, refund, or close")
	}
	if opt.path == "" || opt.requestFile == "" {
		return errors.New("--path and --request-file are required")
	}
	request, err := readJSONMap(opt.requestFile)
	if err != nil {
		return err
	}
	if !opt.live {
		return c.writeJSON(commandResult{Command: "huifu request", Provider: "huifu", Mode: "dry-run", Evidence: map[string]string{"operation": opt.operation, "path": opt.path, "requestKeys": strings.Join(sortedKeys(request), ",")}, Accepted: true})
	}
	if opt.operation != "query" && opt.confirm != "LIVE" {
		return errors.New("financial Huifu operation requires --live --confirm LIVE")
	}
	privateKey, err := readSecretFile(opt.merchantPrivateFile, "GOPAY_HUIFU_MERCHANT_PRIVATE_KEY")
	if err != nil {
		return err
	}
	platformKey, err := readSecretFile(opt.platformPublicFile, "GOPAY_HUIFU_PLATFORM_PUBLIC_KEY")
	if err != nil {
		return err
	}
	if opt.productID == "" || opt.sysID == "" {
		return errors.New("--product-id and --sys-id are required for live Huifu operations")
	}
	client, err := huifu.NewClient(huifu.Config{ProductID: opt.productID, SysID: opt.sysID, RsaMerchantPrivateKey: privateKey, RsaHuifuPublicKey: platformKey, BaseURL: opt.baseURL})
	if err != nil {
		return fmt.Errorf("create huifu client: %w", err)
	}
	ctx, cancel := context.WithTimeout(c.ctx, opt.timeout)
	defer cancel()
	response, err := client.Execute(ctx, opt.path, request)
	if err != nil {
		return c.reportOperationError(commandResult{Command: "huifu request", Provider: "huifu", Mode: "live", Live: true}, fmt.Errorf("huifu operation is not confirmed: %w", err))
	}
	return c.writeJSON(commandResult{Command: "huifu request", Provider: "huifu", Mode: "live", Live: true, Status: response.DataString("trans_stat"), ReturnCode: response.DataString("resp_code"), Accepted: response.IsAccepted(), Evidence: selectEvidence(responseStrings(response), "req_seq_id", "hf_seq_id", "org_req_seq_id", "org_hf_seq_id", "trans_amt", "refund_amt", "trans_stat", "resp_code")})
}

func (c *cli) runShouxinyi(args []string) error {
	if len(args) == 0 {
		return errors.New("shouxinyi requires transfer-submit or transfer-query")
	}
	var opt shouxinyiOptions
	flags := flag.NewFlagSet("gopay shouxinyi", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opt.merchantID, "merchant-id", "", "merchant ID")
	flags.StringVar(&opt.partnerID, "partner-id", "", "partner ID")
	flags.StringVar(&opt.requestID, "request-id", "", "immutable transfer request ID")
	flags.StringVar(&opt.amount, "amount", "", "amount in cents")
	flags.StringVar(&opt.currency, "currency", "CNY", "currency")
	flags.StringVar(&opt.notifyURL, "notify-url", "", "HTTPS notification URL")
	flags.StringVar(&opt.payeeName, "payee-name", "", "payee name")
	flags.StringVar(&opt.bankCardNum, "bank-card-num", "", "payee bank card number")
	flags.StringVar(&opt.bankName, "bank-name", "", "bank name")
	flags.StringVar(&opt.branchBankName, "branch-bank-name", "", "branch bank name")
	flags.StringVar(&opt.merchantPrivateFile, "merchant-private-key-file", "", "merchant RSA private key file")
	flags.StringVar(&opt.platformPublicFile, "platform-public-key-file", "", "platform RSA public key file")
	flags.StringVar(&opt.baseURL, "base-url", "", "首信易 gateway origin")
	flags.BoolVar(&opt.live, "live", false, "allow one real network operation")
	flags.StringVar(&opt.confirm, "confirm", "", "must equal LIVE for a financial submit")
	flags.DurationVar(&opt.timeout, "timeout", 30*time.Second, "operation timeout")
	command := args[0]
	if command != "transfer-submit" && command != "transfer-query" {
		return fmt.Errorf("unknown shouxinyi command %q", command)
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if opt.merchantID == "" || opt.partnerID == "" || opt.requestID == "" {
		return errors.New("--merchant-id, --partner-id, and --request-id are required")
	}
	if opt.timeout <= 0 || opt.timeout > 5*time.Minute {
		return errors.New("--timeout must be between 1s and 5m")
	}
	if command == "transfer-query" {
		if !opt.live {
			return c.writeJSON(commandResult{Command: "shouxinyi transfer-query", Provider: "shouxinyi", Mode: "dry-run", RequestNo: opt.requestID, Accepted: true})
		}
		return c.executeShouxinyiQuery(opt)
	}
	if err := validateShouxinyiTransfer(opt); err != nil {
		return err
	}
	if !opt.live {
		return c.writeJSON(commandResult{Command: "shouxinyi transfer-submit", Provider: "shouxinyi", Mode: "dry-run", RequestNo: opt.requestID, Amount: opt.amount, Accepted: true})
	}
	if opt.confirm != "LIVE" {
		return errors.New("real Shouxinyi transfer requires --live --confirm LIVE")
	}
	return c.executeShouxinyiTransfer(opt)
}

func (c *cli) executeShouxinyiTransfer(opt shouxinyiOptions) error {
	client, err := newShouxinyiClient(opt)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(c.ctx, opt.timeout)
	defer cancel()
	response, err := client.SingleTransferContext(ctx, &shouxinyi.TransferOrder{RequestId: opt.requestID, Amount: opt.amount, Currency: opt.currency, NotifyUrl: opt.notifyURL, Payee: shouxinyi.TransferPayee{Name: opt.payeeName, BankCardNum: opt.bankCardNum, BankName: opt.bankName, BranchBankName: opt.branchBankName}})
	if err != nil {
		return c.reportOperationError(commandResult{Command: "shouxinyi transfer-submit", Provider: "shouxinyi", Mode: "live", Live: true, RequestNo: opt.requestID, Amount: opt.amount}, fmt.Errorf("Shouxinyi transfer is not confirmed: %w", err))
	}
	return c.writeJSON(commandResult{Command: "shouxinyi transfer-submit", Provider: "shouxinyi", Mode: "live", Live: true, RequestNo: response.RequestId, Status: response.Status, ReturnCode: response.Code, Accepted: response.Status == shouxinyi.TransferStatusSuccess})
}

func (c *cli) executeShouxinyiQuery(opt shouxinyiOptions) error {
	client, err := newShouxinyiClient(opt)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(c.ctx, opt.timeout)
	defer cancel()
	response, err := client.SingleTransferQueryContext(ctx, opt.requestID)
	if err != nil {
		return c.reportOperationError(commandResult{Command: "shouxinyi transfer-query", Provider: "shouxinyi", Mode: "live", Live: true, RequestNo: opt.requestID}, fmt.Errorf("Shouxinyi transfer query is not confirmed: %w", err))
	}
	return c.writeJSON(commandResult{Command: "shouxinyi transfer-query", Provider: "shouxinyi", Mode: "live", Live: true, RequestNo: response.RequestId, Amount: response.Amount, Status: response.Status, ReturnCode: response.Code, Accepted: response.Status == shouxinyi.TransferStatusSuccess})
}

func newShouxinyiClient(opt shouxinyiOptions) (*shouxinyi.Client, error) {
	privateText, err := readSecretFile(opt.merchantPrivateFile, "GOPAY_SHOUXINYI_MERCHANT_PRIVATE_KEY")
	if err != nil {
		return nil, err
	}
	publicText, err := readSecretFile(opt.platformPublicFile, "GOPAY_SHOUXINYI_PLATFORM_PUBLIC_KEY")
	if err != nil {
		return nil, err
	}
	privateKey, err := parseRSAPrivateKey(privateText)
	if err != nil {
		return nil, fmt.Errorf("parse Shouxinyi private key: %w", err)
	}
	publicKey, err := parseRSAPublicKey(publicText)
	if err != nil {
		return nil, fmt.Errorf("parse Shouxinyi public key: %w", err)
	}
	client, err := shouxinyi.NewClient(opt.merchantID, opt.partnerID, privateKey, publicKey, opt.baseURL)
	if err != nil {
		return nil, fmt.Errorf("create Shouxinyi client: %w", err)
	}
	return client, nil
}

var centsPattern = regexp.MustCompile(`^[0-9]+$`)

func validateShouxinyiTransfer(opt shouxinyiOptions) error {
	if !centsPattern.MatchString(opt.amount) || opt.amount == "0" {
		return errors.New("--amount must be a positive integer number of cents")
	}
	if opt.currency != "CNY" || opt.payeeName == "" || opt.bankCardNum == "" {
		return errors.New("--currency must be CNY and payee fields are required")
	}
	if opt.notifyURL != "" {
		u, err := url.Parse(opt.notifyURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			return errors.New("--notify-url must be an HTTPS URL")
		}
	}
	return nil
}

func readJSONMap(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read request file: %w", err)
	}
	var result map[string]any
	if err := paywire.DecodeObject(data, paywire.Limit, &result); err != nil {
		return nil, fmt.Errorf("request file must be one valid JSON object: %w", err)
	}
	return result, nil
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func responseStrings(response *huifu.Response) map[string]string {
	result := make(map[string]string)
	for _, key := range []string{"req_seq_id", "hf_seq_id", "org_req_seq_id", "org_hf_seq_id", "trans_amt", "refund_amt", "trans_stat", "resp_code"} {
		if value := response.DataString(key); value != "" {
			result[key] = value
		}
	}
	return result
}

func parseRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	data := []byte(strings.TrimSpace(raw))
	if block, _ := pem.Decode(data); block != nil {
		data = block.Bytes
	} else {
		decoded, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(data)), ""))
		if err != nil {
			return nil, errors.New("private key is neither PEM nor base64 DER")
		}
		data = decoded
	}
	if key, err := x509.ParsePKCS8PrivateKey(data); err == nil {
		if privateKey, ok := key.(*rsa.PrivateKey); ok {
			return privateKey, nil
		}
	}
	return x509.ParsePKCS1PrivateKey(data)
}

func parseRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	data := []byte(strings.TrimSpace(raw))
	if block, _ := pem.Decode(data); block != nil {
		data = block.Bytes
	}
	if key, err := x509.ParsePKIXPublicKey(data); err == nil {
		if publicKey, ok := key.(*rsa.PublicKey); ok {
			return publicKey, nil
		}
	}
	if key, err := x509.ParsePKCS1PublicKey(data); err == nil {
		return key, nil
	}
	if cert, err := x509.ParseCertificate(data); err == nil {
		if publicKey, ok := cert.PublicKey.(*rsa.PublicKey); ok {
			return publicKey, nil
		}
	}
	return nil, errors.New("public key is not a supported RSA key")
}
