package main

import (
	"fmt"
	"homework05/CounterAbiGen"
)

// 配置项
const (
	rpcURL       = "https://sepolia.infura.io/v3/a61ca0b2a37a4030906545b8f0001be4"
	senderPriv   = "6fc28238d5e1af43927289f42050b9b17eb2cab68b74985d5d730c79f3642a02"
	receiverAddr = "0x8698EEd31291c2729c206377E568BFAe16922fe6"
	queryNum     = 0 // 0=最新区块

	localRpcUrl = ""
)

func main() {
	fmt.Println("hello world")
	// ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	// defer cancel()

	// client, err := ethclient.DialContext(ctx, rpcURL)

	// if err != nil {
	// 	log.Fatalf("failed to connect to Ethereum node: %v", err)
	// }

	// blockOps.GetLatastBlockAndPrint(client, ctx)

	// fmt.Println("交易开始")
	// // 转账0.0001wei
	// amountWei := big.NewInt(1e14)
	// tx.SendEIP1559Tx(ctx, client, senderPriv, receiverAddr, amountWei)
	// fmt.Println("交易结束")

	CounterAbiGen.PrintCounter()
}
