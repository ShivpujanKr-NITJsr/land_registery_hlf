@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\debug-mode.ps1" %*
