# -*- coding: utf-8 -*-
"""构建 Windows 托盘宿主（agnes-hub-tray），并把产物复制到发布目录。

用法：
    python tools/build_tray.py                      # 构建并复制到项目根目录的 dist-tray/
    python tools/build_tray.py --out D:\\path\\to\\release   # 直接复制到发布包目录

前置：
    - 本机安装 .NET 8 SDK（dotnet --version ≥ 8.0）
    - 源码在 tray/ 子目录（C# WinForms，零 NuGet 依赖）

产物（复制到 --out 目录）：
    agnes-hub-tray.exe   单文件可执行程序（框架依赖，需系统装 .NET 8 Desktop Runtime）
    agnes-hub-tray.ico   托盘图标（Agnes 官方标志）
    tray-config.json     配置模板（相对路径，开箱即用）
"""

import argparse
import os
import shutil
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TRAY = os.path.join(ROOT, "tray")
PUBLISH = os.path.join(TRAY, "publish")


# 调用 dotnet publish 构建托盘程序，返回产物目录。
def build():
    if not os.path.isdir(TRAY):
        raise RuntimeError("托盘源码目录不存在：" + TRAY)
    cmd = [
        "dotnet", "publish", os.path.join(TRAY, "agnes-hub-tray.csproj"),
        "-c", "Release",
        "-r", "win-x64",
        "--self-contained", "false",
        "-p:PublishSingleFile=true",
        "-o", PUBLISH,
    ]
    print("构建命令：", " ".join(cmd))
    subprocess.run(cmd, check=True, cwd=TRAY)
    exe = os.path.join(PUBLISH, "agnes-hub-tray.exe")
    if not os.path.isfile(exe):
        raise RuntimeError("构建成功但未找到产物：" + exe)
    return exe


# 把 exe / ico / 配置模板复制到目标目录。
def deploy(out_dir, exe):
    os.makedirs(out_dir, exist_ok=True)
    items = [
        (exe, "agnes-hub-tray.exe"),
        (os.path.join(TRAY, "app.ico"), "agnes-hub-tray.ico"),
        (os.path.join(TRAY, "tray-config.example.json"), "tray-config.json"),
    ]
    for src, name in items:
        if not os.path.isfile(src):
            raise RuntimeError("缺少文件：" + src)
        dst = os.path.join(out_dir, name)
        shutil.copy2(src, dst)
        print("部署：", dst, os.path.getsize(dst), "bytes")


def main():
    ap = argparse.ArgumentParser(description="构建并部署 agnes-hub 托盘宿主")
    ap.add_argument("--out", default=os.path.join(ROOT, "dist-tray"),
                    help="产物输出目录（默认项目根/dist-tray）")
    args = ap.parse_args()
    try:
        exe = build()
        deploy(args.out, exe)
    except (RuntimeError, subprocess.CalledProcessError) as e:
        print("构建失败：", e, file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
