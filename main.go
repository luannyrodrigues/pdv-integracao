package main

import (
	ifood "pdv/ifood"
)

func main() {
	cliIfood := ifood.ClienteHttp_Create()

	cliIfood.F_Get_Merchants("token")
}
