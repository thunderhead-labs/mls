generate_models:
	echo "Generating models..."
	sqlite3 test.db < $(schema)
	
	printf '%s\n' '[sqlite3]' 'dbname="test.db"' > test.sqlboiler.toml
	# save cat schema to a var
	
	printf 'package models \nconst Schema = "%s"' '$(shell cat $(schema))' > models/schema.go

	sqlboiler --wipe --config test.sqlboiler.toml sqlite3

	echo "Removing redundant files..."

	# rm test.sqlboiler.toml
	rm test.db

compile_soldity:
	echo "Compiling solidity..."
	solcjs --include-path ./contracts/ --abi --bin --overwrite -o ./contracts/build ./contracts/*.sol
	abigen --abi=./contracts/build/__contracts_MLS_sol_stFlip.abi --bin=./contracts/build/__contracts_MLS_sol_stFlip.bin --pkg=MLS --out=./contracts/mls/MLS.go
	abigen --abi=./contracts/build/__contracts_Rebaser_sol_Rebaser.abi --bin=./contracts/build/__contracts_Rebaser_sol_Rebaser.bin --pkg=Rebaser --out=./contracts/rebaser/Rebaser.go

run_tests:
	go test -v ./test
