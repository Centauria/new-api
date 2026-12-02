package zhipu_4v

import (
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetRequestURLResponses(t *testing.T) {
	tests := []struct {
		name     string
		baseURL  string
		expected string
	}{
		{name: "glm coding plan", baseURL: "glm-coding-plan", expected: "https://open.bigmodel.cn/api/v1/responses"},
		{name: "glm coding plan international", baseURL: "glm-coding-plan-international", expected: "https://api.z.ai/api/v1/responses"},
		{name: "plain base url", baseURL: "https://open.bigmodel.cn", expected: "https://open.bigmodel.cn/api/v1/responses"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := &relaycommon.RelayInfo{
				RelayMode:   relayconstant.RelayModeResponses,
				RelayFormat: types.RelayFormatOpenAIResponses,
				ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: tt.baseURL},
			}

			url, err := (&Adaptor{}).GetRequestURL(info)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, url)
		})
	}
}
