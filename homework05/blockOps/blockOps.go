package blockOps

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

func GetLatastBlockAndPrint(client *ethclient.Client, ctx context.Context) {
	// 最新区块
	latestBlock, err := client.BlockByNumber(ctx, nil)
	if err != nil {
		log.Fatalf("failed to get latest block: %v", err)
	}

	printBlockInfo("Latest Block", latestBlock)
}

func printBlockInfo(title string, block *types.Block) {

	fmt.Println("======================================")
	fmt.Println(title)
	fmt.Println("======================================")
	fmt.Printf("Block: %+v\n", block)

	fmt.Printf("Number: %d\n", block.Number().Uint64())
	fmt.Printf("Hash : %s\n", block.Hash().Hex())

	// 事件信息
	blockTime := time.Unix(int64(block.Time()), 0)
	fmt.Printf("time : %s\n", blockTime.Format(time.RFC3339))
	fmt.Printf("time : %s\n", blockTime.Local().Format("2006-01-02 15:04:05 MST"))

	// 交易数量
	fmt.Printf("Transaction Number : %d\n", block.Transactions().Len())

}
