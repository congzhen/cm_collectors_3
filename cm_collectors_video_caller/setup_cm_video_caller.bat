@echo off
REM 自动注册cmcollectorsvideoplay协议

REM 设置UTF-8代码页以避免乱码
chcp 65001 >nul

REM 检查是否以管理员权限运行
net session >nul 2>&1
if %errorLevel% neq 0 (
    echo 错误: 此脚本需要以管理员权限运行。
    pause
    exit /b
)


set "CALLER=%~dp0cm_collectors_video_caller.exe"
if not exist "%CALLER%" (
    echo 未找到云播插件，请完整解压后再安装。
    pause
    exit /b 1
)
set "PROTOCOL=HKCR\cmcollectorsvideoplay"
reg add "%PROTOCOL%" /ve /d "URL:Video Player Protocol" /f || goto failed
reg add "%PROTOCOL%" /v "URL Protocol" /d "" /f || goto failed
reg add "%PROTOCOL%\shell\open\command" /ve /d "\"%CALLER%\" \"%%1\"" /f || goto failed
echo 协议注册完成！
pause
exit /b 0

:failed
echo 注册协议失败。
pause
exit /b 1
