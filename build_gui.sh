#!/bin/bash

# Windows GUI应用程序构建脚本
# 专注于构建Fyne GUI版本

echo "正在构建Windows GUI版本（无控制台窗口）..."
echo "注意：Fyne框架需要完整的CGO和OpenGL支持"

export GOOS="windows"
export GOARCH="amd64"
export CGO_ENABLED="1"  # Fyne需要CGO

# 检测环境并尝试启用CGO
if [[ "$OSTYPE" == "msys" || "$MSYSTEM" != "" ]]; then
    echo "检测到MSYS2环境"
    # 尝试启用CGO
    export CGO_ENABLED="1"
    if command -v gcc &> /dev/null; then
        echo "找到GCC编译器，尝试CGO构建..."
    else
        echo "警告：未找到GCC，CGO可能无法正常工作"
    fi
else
    echo "交叉编译环境，CGO可能被禁用"
    export CGO_ENABLED="1"  # 先尝试启用，失败再说
fi

# 尝试构建GUI版本
echo "执行: go build -ldflags=\"-H=windowsgui\" -o ipsetlist_gui.exe"
go build -ldflags="-H=windowsgui" -o ipsetlist_gui.exe

# 检查构建结果
if [ $? -eq 0 ] && [ -f "ipsetlist_gui.exe" ]; then
    echo "✅ GUI版本构建成功！输出文件: ipsetlist_gui.exe"
    echo "文件大小: $(ls -lh ipsetlist_gui.exe 2>/dev/null | awk '{print $5}')"
    echo "✅ 这是完整的Fyne GUI应用程序（无控制台窗口）"
    exit 0
fi

# 构建失败，提供CLI替代方案
echo "❌ GUI版本构建失败！"
echo ""
echo "失败原因分析："
echo "- Fyne框架需要CGO支持和OpenGL库"
echo "- 当前环境缺少Windows平台的OpenGL开发依赖"
echo "- 交叉编译环境下CGO构建约束限制"
echo ""
echo "🔧 解决方案："
echo ""
echo "方案1️⃣：在Windows系统上直接构建（推荐）"
echo "   在原生Windows系统上运行："
echo "   go build -ldflags=\"-H=windowsgui\" -o ipsetlist_gui.exe"
echo ""
echo "方案2️⃣：MSYS2完整环境"
echo "   确保安装完整MSYS2工具链："
echo "   pacman -S mingw-w64-x86_64-gcc mingw-w64-x86_64-opengl"
echo "   ./build_gui.sh"
echo ""
echo "方案3️⃣：使用CLI版本（功能完整）"
echo "   设置环境变量：export IPSETLIST_CLI=1"
echo "   然后运行：go build -o ipsetlist.exe"
echo "   使用：./ipsetlist.exe list"
echo ""
echo "💡 重要说明："
echo "- CLI版本功能完整，只是没有图形界面"
echo "- 控制台版本在功能上与GUI版本完全相同"
echo "- 建议优先解决构建环境问题而非放弃GUI功能"

exit 1