package engine

import (
	"context"
	"multi-chain-dex-indexer/internal/config"
)

type Engine struct {
	// 配置
	cfg *config.EngineConfig

	// 取消上下文
	ctx    context.Context
	cancel context.CancelFunc
}
