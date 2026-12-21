@echo off
setlocal
cd /d "%~dp0"
contract.exe setup
if errorlevel 1 pause
