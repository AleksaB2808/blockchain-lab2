package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Transaction struct {
	Sender    string  `json:"sender"`
	Recipient string  `json:"recipient"`
	Amount    float64 `json:"amount"`
}

type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	Proof        int           `json:"proof"`
	PreviousHash string        `json:"previous_hash"`
	Hash         string        `json:"hash"`
}

type Blockchain struct {
	Chain   []Block       `json:"chain"`
	Mempool []Transaction `json:"mempool"`
}

func NewBlockchain() *Blockchain {
	bc := &Blockchain{
		Chain:   []Block{},
		Mempool: []Transaction{},
	}
	bc.createGenesisBlock()
	return bc
}

func (bc *Blockchain) createGenesisBlock() {
	block := Block{
		Index:        1,
		Timestamp:    time.Now().Unix(),
		Transactions: []Transaction{},
		Proof:        100,
		PreviousHash: "0",
	}
	block.Hash = calculateHash(block)
	bc.Chain = append(bc.Chain, block)
}

func calculateHash(block Block) string {
	data := strconv.Itoa(block.Index) +
		strconv.FormatInt(block.Timestamp, 10) +
		strconv.Itoa(block.Proof) +
		block.PreviousHash

	for _, tx := range block.Transactions {
		data += tx.Sender + tx.Recipient + fmt.Sprintf("%.2f", tx.Amount)
	}

	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (bc *Blockchain) AddTransaction(tx Transaction) {
	bc.Mempool = append(bc.Mempool, tx)
}

func validProof(lastProof, proof int) bool {
	guess := fmt.Sprintf("%d%d", lastProof, proof)
	hash := sha256.Sum256([]byte(guess))
	hashString := hex.EncodeToString(hash[:])
	return hashString[:4] == "0000"
}

func proofOfWork(lastProof int) int {
	proof := 0
	for !validProof(lastProof, proof) {
		proof++
	}
	return proof
}

func (bc *Blockchain) MineBlock() Block {
	lastBlock := bc.Chain[len(bc.Chain)-1]
	newProof := proofOfWork(lastBlock.Proof)

	block := Block{
		Index:        len(bc.Chain) + 1,
		Timestamp:    time.Now().Unix(),
		Transactions: bc.Mempool,
		Proof:        newProof,
		PreviousHash: lastBlock.Hash,
	}
	block.Hash = calculateHash(block)

	bc.Chain = append(bc.Chain, block)
	bc.Mempool = []Transaction{}

	return block
}

func responseJSON(status string, data interface{}) gin.H {
	return gin.H{
		"status": status,
		"data":   data,
	}
}

func main() {
	blockchain := NewBlockchain()

	r := gin.Default()

	r.GET("/blockchain", func(c *gin.Context) {
		c.JSON(http.StatusOK, responseJSON("success", gin.H{
			"chain":   blockchain.Chain,
			"mempool": blockchain.Mempool,
			"length":  len(blockchain.Chain),
		}))
	})

	r.POST("/transaction", func(c *gin.Context) {
		var tx Transaction

		if err := c.ShouldBindJSON(&tx); err != nil {
			c.JSON(http.StatusBadRequest, responseJSON("error", "Невірний JSON"))
			return
		}

		if tx.Sender == "" || tx.Recipient == "" || tx.Amount <= 0 {
			c.JSON(http.StatusBadRequest, responseJSON("error", "Некоректні дані транзакції"))
			return
		}

		blockchain.AddTransaction(tx)

		c.JSON(http.StatusOK, responseJSON("success", gin.H{
			"message": "Транзакцію додано в Mempool",
			"tx":      tx,
			"count":   len(blockchain.Mempool),
		}))
	})

	r.GET("/mine", func(c *gin.Context) {
		block := blockchain.MineBlock()
		c.JSON(http.StatusOK, responseJSON("success", block))
	})

	fmt.Println("Сервер запущено: http://localhost:8088")
	if err := r.Run(":8088"); err != nil {
		fmt.Println("Помилка запуску сервера:", err)
	}
}
