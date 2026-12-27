package huiju

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"time"
)

func (c *JoinClient) send(reqURL, contentType string, body []byte) ([]byte, error) {
	ctx := c.context()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", contentType)
	client := c.httpClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &GatewayHTTPError{StatusCode: resp.StatusCode}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxGatewayBody+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxGatewayBody {
		return nil, errors.New("汇聚网关响应超过1MiB限制")
	}
	return data, nil
}
