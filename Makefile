compile_soldity:
	echo "Compiling solidity..."
	solcjs --include-path ./contracts/ --abi --bin --overwrite -o ./contracts/build ./contracts/*.sol
	abigen --abi=./contracts/build/__contracts_MLS_sol_stFlip.abi --bin=./contracts/build/__contracts_MLS_sol_stFlip.bin --pkg=MLS --out=./contracts/mls/MLS.go
	abigen --abi=./contracts/build/__contracts_Rebaser_sol_Rebaser.abi --bin=./contracts/build/__contracts_Rebaser_sol_Rebaser.bin --pkg=Rebaser --out=./contracts/rebaser/Rebaser.go

run_tests:
	go test -v ./test
