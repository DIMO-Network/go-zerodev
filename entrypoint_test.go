package zerodev

import (
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Expected hashes come from EntryPoint v0.7's own getUserOpHash on Polygon (chain 137).
func TestGetUserOperationHashMatchesEntryPoint(t *testing.T) {
	ep, err := NewEntrypoint07(nil, big.NewInt(137))
	if err != nil {
		t.Fatal(err)
	}
	nonce, _ := new(big.Int).SetString("3e42363232313c00000000000003d4", 16)

	tests := []struct {
		name string
		op   UserOperation
		want string
	}{
		{
			// UltraRelay sponsorship: no paymaster, zero fees. The EntryPoint packs
			// paymasterAndData as empty bytes, not 32 zero bytes of gas limits.
			name: "no paymaster",
			op: UserOperation{
				Sender:                        common.HexToAddress("0x4DCB6221183f2f59a3837B22eE28357075Da5d6F"),
				Nonce:                         nonce,
				CallData:                      common.FromHex("0xe9ae5c53"),
				VerificationGasLimit:          big.NewInt(0x1c6d1),
				CallGasLimit:                  big.NewInt(0x3fc3),
				PreVerificationGas:            big.NewInt(72361),
				MaxFeePerGas:                  big.NewInt(0),
				MaxPriorityFeePerGas:          big.NewInt(0),
				PaymasterVerificationGasLimit: big.NewInt(0),
				PaymasterPostOpGasLimit:       big.NewInt(0),
			},
			want: "0x3265d5ae9989abf1bfdf749688e2cf43b4421c7da6257418ea90c8aebeff13a8",
		},
		{
			// Mint of SD 169248, tx 0x11c47d80…1687 (2026-12-17), with a paymaster.
			name: "with paymaster",
			op:   mintedOp169248(t),
			want: "0x3b06ffc5633335d07a5a8e3952098c919e756b3230537ad7d145ea836f7a8ec7",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ep.GetUserOperationHash(&tt.op)
			if err != nil {
				t.Fatal(err)
			}
			if got.Hex() != tt.want {
				t.Fatalf("hash = %s, want %s", got.Hex(), tt.want)
			}
		})
	}
}

func mintedOp169248(t *testing.T) UserOperation {
	t.Helper()
	callData, err := os.ReadFile("testdata/mint-169248-calldata.hex")
	if err != nil {
		t.Fatal(err)
	}
	nonce, _ := new(big.Int).SetString("3e42363232313c00000000000003d3", 16)
	return UserOperation{
		Sender:                        common.HexToAddress("0x4DCB6221183f2f59a3837B22eE28357075Da5d6F"),
		Nonce:                         nonce,
		CallData:                      common.FromHex(strings.TrimSpace(string(callData))),
		VerificationGasLimit:          big.NewInt(0x1d84f),
		CallGasLimit:                  big.NewInt(0xdb8ee),
		PreVerificationGas:            big.NewInt(60825),
		MaxPriorityFeePerGas:          big.NewInt(0x2343222b48),
		MaxFeePerGas:                  big.NewInt(0xaad8644dcf),
		Paymaster:                     common.FromHex("0x777777777777aec03fd955926dbf81597e66834c"),
		PaymasterVerificationGasLimit: big.NewInt(0xb578),
		PaymasterPostOpGasLimit:       big.NewInt(1),
		PaymasterData:                 common.FromHex("0x0000006b24382d00000000000069f4ae8e2f9c10af394211725e1c8fe5d19aa9effa3ba53557d988e96297fdfe3b8ecbb80fd95d56864bad87cca15ece3336188bef5255c63c0ca81ed9c418901b"),
	}
}
