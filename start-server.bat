@echo off
echo 🔥 Iniciando o servidor escolar em Go...
echo ----------------------------------------

REM Navega até o diretório do main.go (caso precise)
cd cmd\server

REM Roda o servidor
go run main.go

REM Volta para a raiz (opcional, caso precise rodar outro comando depois)
cd ../..
