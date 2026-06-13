package tx

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 配置项
const (
	rpcURL       = "https://sepolia.infura.io/v3/xxx"
	senderPriv   = "yyy"
	receiverAddr = "zzz"
	queryNum     = 0 // 0=最新区块
)

// sendEIP1559Tx 构造并发送 EIP-1559 动态手续费交易（ETH转账）
func SendEIP1559Tx(ctx context.Context, client *ethclient.Client, privKeyHex, toAddrHex string, amountWei *big.Int) (common.Hash, error) {
	// 1. 解析私钥
	rawKey := strings.TrimPrefix(privKeyHex, "0x")
	privKey, err := crypto.HexToECDSA(rawKey)
	if err != nil {
		return common.Hash{}, fmt.Errorf("解析私钥失败: %w", err)
	}

	// 2. 解析接收地址
	toAddr := common.HexToAddress(toAddrHex)
	fromAddr := crypto.PubkeyToAddress(privKey.PublicKey)
	log.Printf("发送方: %s", fromAddr.Hex())
	log.Printf("接收方: %s", toAddr.Hex())

	// 3. 获取发送账户最新 nonce
	nonce, err := client.PendingNonceAt(ctx, fromAddr)
	if err != nil {
		fmt.Printf("获取 nonce 失败: %w", err)
		return common.Hash{}, fmt.Errorf("获取 nonce 失败: %w", err)
	}

	// 4. 获取 EIP-1559 推荐手续费
	// GasTipCap: 矿工小费
	gasTipCap, err := client.SuggestGasTipCap(ctx)
	if err != nil {
		fmt.Printf("获取 GasTipCap 失败: %w", err)
		return common.Hash{}, fmt.Errorf("获取 GasTipCap 失败: %w", err)
	}

	gasTipCap.Mul(gasTipCap, big.NewInt(20))

	// GasFeeCap: 手续费上限 = 基础费 + 小费，这里简单放大保证打包成功
	baseFee, err := client.SuggestGasPrice(ctx)
	if err != nil {
		fmt.Printf("获取基础费失败: %w", err)
		return common.Hash{}, fmt.Errorf("获取基础费失败: %w", err)
	}
	gasFeeCap := new(big.Int).Add(baseFee, gasTipCap)

	// 5. 获取链 ID (Sepolia 链ID: 11155111)
	chainID, err := client.ChainID(ctx)
	if err != nil {
		fmt.Printf("获取链ID失败: %w", err)
		return common.Hash{}, fmt.Errorf("获取链ID失败: %w", err)
	}

	// 6. 构造 EIP-1559 动态手续费交易 DynamicFeeTx
	gasLimit := uint64(21000) // 普通ETH转账固定GasLimit
	txData := &types.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     nonce,
		GasTipCap: gasTipCap, // 矿工小费
		GasFeeCap: gasFeeCap, // 总手续费上限
		Gas:       gasLimit,
		To:        &toAddr,
		Value:     amountWei, // 转账金额(wei)
		Data:      []byte{},  // 纯ETH转账，data为空
	}

	// 7. 包装为交易对象
	tx := types.NewTx(txData)

	// 8. 签名交易
	signer := types.NewLondonSigner(chainID)
	signedTx, err := types.SignTx(tx, signer, privKey)
	if err != nil {
		fmt.Printf("交易签名失败: %w", err)
		return common.Hash{}, fmt.Errorf("交易签名失败: %w", err)
	}

	// 9. 广播交易到网络
	if err := client.SendTransaction(ctx, signedTx); err != nil {
		fmt.Printf("广播交易失败: %w", err)
		return common.Hash{}, fmt.Errorf("广播交易失败: %w", err)
	}

	// 等待交易确认
	waitForTransaction(ctx, client, signedTx.Hash())

	// 返回交易哈希
	return signedTx.Hash(), nil
}

func waitForTransaction(ctx context.Context, client *ethclient.Client, txHash common.Hash) {
	watiCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-watiCtx.Done():
			fmt.Printf("\nTimeout waiting for transaction confirmation.\n")
			fmt.Printf("You can check the transaction status later:\n")
			fmt.Printf("  go run main.go --mode parse-event --tx %s\n", txHash.Hex())
			return
		case <-ticker.C:
			receipt, err := client.TransactionReceipt(watiCtx, txHash)
			if err != nil {
				continue
			}

			// 交易已确认
			fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
			fmt.Printf("Transaction Confirmed!\n")
			fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
			fmt.Printf("Status       : %d (1=success, 0=failed)\n", receipt.Status)
			fmt.Printf("Block Number : %d\n", receipt.BlockNumber.Uint64())
			fmt.Printf("Block Hash   : %s\n", receipt.BlockHash.Hex())
			fmt.Printf("Gas Used     : %d / %d\n", receipt.GasUsed, receipt.GasUsed)
			fmt.Printf("Logs Count   : %d\n", len(receipt.Logs))

			if receipt.Status == 0 {
				fmt.Printf("\n⚠️  Transaction failed! Check the transaction on block explorer.\n")
			} else {
				fmt.Printf("\n✅ Transaction successful!\n")
				if len(receipt.Logs) > 0 {
					fmt.Printf("\nTo parse Transfer event from this transaction:\n")
					fmt.Printf("  go run main.go --mode parse-event --tx %s\n", txHash.Hex())
				}
			}
			fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
			return
		}

	}

}
