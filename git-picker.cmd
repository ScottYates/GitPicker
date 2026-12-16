@echo off
setlocal

rem The folder is everything typed after the launcher, joined back together.
rem A path with a space in it can be typed with or without quotes: without
rem them the shell hands over one argument per word, so taking only the first
rem one would open a folder that is not there.
rem
rem The folder the launcher itself is in is taken before any of that, because
rem shift moves %0 along with the arguments and %~dp0 would then be the
rem folder that was asked for rather than the one the launcher is in.

set "here=%~dp0"

if "%~1"=="" (
    echo Usage: %~nx0 "folder"
    exit /b 1
)

set "folder=%~1"

:collect
shift
if "%~1"=="" goto open
set "folder=%folder% %~1"
goto collect

:open
pushd "%folder%"
if errorlevel 1 (
    echo Could not open folder: "%folder%"
    exit /b 1
)

"%here%bin\git-picker.exe"
set "result=%errorlevel%"

popd
exit /b %result%
