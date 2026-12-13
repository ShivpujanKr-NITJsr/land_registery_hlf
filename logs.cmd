@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\watch-logs.ps1" %*
