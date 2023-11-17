compile_soldity:
	echo "Compiling solidity..."
	abigen --abi=./stflip-contracts/abi/stFlip.json --bin=./stflip-contracts/abi/stFlip.bin --pkg=MLS --out .contracts/mls/MLS.go
	abigen --abi=./contracts/build/__contracts_Rebaser_sol_Rebaser.abi --bin=./contracts/build/__contracts_Rebaser_sol_Rebaser.bin --pkg=Rebaser --out=./contracts/rebaser/Rebaser.go

run_tests:
	go test -v ./test
