FROM mcr.microsoft.com/devcontainers/go:1-1.23-bookworm

# 配置中科大源
# RUN . /etc/os-release && \
#     ARCH=$(dpkg --print-architecture) && \
#     if [ "$ARCH" = "arm64" ]; then \
#         MIRROR_URL="https://mirrors.ustc.edu.cn/ubuntu-ports" ; \
#     else \
#         MIRROR_URL="https://mirrors.ustc.edu.cn/ubuntu" ; \
#     fi && \
#     echo "deb $MIRROR_URL $VERSION_CODENAME main restricted universe multiverse\n\
# deb $MIRROR_URL $VERSION_CODENAME-updates main restricted universe multiverse\n\
# deb $MIRROR_URL $VERSION_CODENAME-backports main restricted universe multiverse\n\
# deb $MIRROR_URL $VERSION_CODENAME-security main restricted universe multiverse" > /etc/apt/sources.list

# 安装常用工具
RUN apt-get update && apt-get install -y \
    mariadb-client \
    && rm -rf /var/lib/apt/lists/*

# 设置工作目录
WORKDIR /workspace

USER vscode