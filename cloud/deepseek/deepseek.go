package deepseek

import (
	"context"
	"fmt"
	"net/http"

	"github.com/shopspring/decimal"

	"xn--gckvb8fzb.com/cloudcash/lib"
)

const endpoint = "https://api.deepseek.com/user/balance"

type DeepSeek struct {
	cfg *lib.Config
	c   *http.Client
}

type balanceInfo struct {
	Currency     string `json:"currency"`
	TotalBalance string `json:"total_balance"`
}

type balance struct {
	BalanceInfos []balanceInfo `json:"balance_infos"`
}

func New(config *lib.Config) (*DeepSeek, error) {
	if !lib.HasSecret(
		config.Service.DeepSeek.APIKey,
		config.Service.DeepSeek.APIKeyCommand,
	) {
		return nil, lib.ErrNotConfigured
	}

	s := new(DeepSeek)

	s.cfg = config

	return s, nil
}

func (s *DeepSeek) client(ctx context.Context) (*http.Client, error) {
	if s.c != nil {
		return s.c, nil
	}

	apiKey, err := lib.Secret(
		ctx,
		s.cfg.Service.DeepSeek.APIKey,
		s.cfg.Service.DeepSeek.APIKeyCommand,
	)
	if err != nil {
		return nil, err
	}

	s.c = lib.NewBearerHTTPClient(apiKey)

	return s.c, nil
}

func (s *DeepSeek) GetServiceStatus(ctx context.Context) (*lib.ServiceStatus, error) {
	c, err := s.client(ctx)
	if err != nil {
		return nil, err
	}

	b := new(balance)
	if err := lib.GetJSON(ctx, c, endpoint, nil, b); err != nil {
		return nil, err
	}

	status := new(lib.ServiceStatus)

	info, ok := selectBalance(b.BalanceInfos)
	if !ok {
		return status, nil
	}

	total, err := decimal.NewFromString(info.TotalBalance)
	if err != nil {
		return nil, fmt.Errorf("total_balance %q: %w", info.TotalBalance, err)
	}

	status.Currency = info.Currency
	status.AccountBalance = total

	return status, nil
}

func selectBalance(infos []balanceInfo) (balanceInfo, bool) {
	if len(infos) == 0 {
		return balanceInfo{}, false
	}

	for _, info := range infos {
		total, err := decimal.NewFromString(info.TotalBalance)
		if err == nil && total.IsPositive() {
			return info, true
		}
	}

	return infos[0], true
}
