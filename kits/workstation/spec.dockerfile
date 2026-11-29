########################################################################################################################
# Stage 1: Build Start-AgentSession as a static binary

FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS builder

ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src

# The module's dependencies download in a layer of their own, rebuilt only when go.mod or go.sum changes

COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ .

# The variables prefix the go build command, so it sees them: on lines of their own they would not be exported

RUN <<EOF
set -o errexit -o nounset
CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" go build -trimpath -ldflags="-s -w" -o /out/Start-AgentSession .
EOF

########################################################################################################################
# Stage 2: Final workstation image

FROM docker/sandbox-templates:shell

ARG USERNAME=agent
ARG TARGETARCH

# Every RUN in this stage runs under bash with errexit and pipefail, so a download that fails inside a pipe fails the
# build rather than installing nothing

SHELL ["/bin/bash", "-o", "errexit", "-o", "pipefail", "-c"]

# The steps run from the input that changes least to the input that changes most: the system's packages, then the
# downloads, then the files this repository edits. Docker reruns every step after the first whose input changed, so
# editing a workstation command or Start-AgentSession reruns only the steps that copy it, and downloads nothing.

# 1. Install standalone VS Code CLI (ARM64 and AMD64). Its Linux downloads are the static alpine builds, which run on
#    any Linux: there is no cli-linux-arm64 or cli-linux-x64.

USER root

RUN <<EOF
set -o errexit -o nounset -o pipefail -o xtrace
case "${TARGETARCH}" in
    arm64) VSCODE_ARCH="cli-alpine-arm64" ;;
    amd64) VSCODE_ARCH="cli-alpine-x64" ;;
    *) echo "Unsupported architecture: ${TARGETARCH}" && exit 1 ;;
esac
curl -fsSL "https://code.visualstudio.com/sha/download?build=stable&os=${VSCODE_ARCH}" -o /tmp/vscode_cli.tar.gz
tar -xf /tmp/vscode_cli.tar.gz -C /usr/local/bin code
rm -f /tmp/vscode_cli.tar.gz
chmod +x /usr/local/bin/code
EOF

# 2. Restore man and add bash completion. The base image is a minimized Ubuntu, whose /usr/bin/man is a stand-in that
#    only says the system has been minimized, diverted from the real one; the stand-in goes and man-db brings the real
#    man, so man and every workstation command's --help show the command's man page. The system's own man pages stay
#    excluded. bash-completion loads the completions under ~/.local/share/bash-completion, and /etc/bash.bashrc, which
#    leaves it commented out, is made to load it in every interactive shell.

RUN <<EOF
set -o errexit -o nounset -o pipefail -o xtrace
if [ "$(dpkg-divert --truename /usr/bin/man)" = /usr/bin/man.REAL ]; then
    rm -f /usr/bin/man
    dpkg-divert --quiet --remove --rename /usr/bin/man
fi
apt-get update
apt-get install --yes --no-install-recommends bash-completion man-db
rm -rf /var/lib/apt/lists/*
cat >>/etc/bash.bashrc <<'BASHRC'

# Completion in every interactive shell, the workstation's commands among them (kits/workstation)
if ! shopt -oq posix && [ -r /usr/share/bash-completion/bash_completion ]; then
    . /usr/share/bash-completion/bash_completion
fi
BASHRC
EOF

# 3. Switch to user space for home-directory installs and worktree root

USER ${USERNAME}
ENV HOME="/home/${USERNAME}"
ENV PATH="${HOME}/.local/bin:${PATH}"

RUN mkdir -p "${HOME}/.local/bin" \
             "${HOME}/.local/share/shell/functions" \
             "${HOME}/Workspace/NobleFactor"

# 4. Install agent CLIs into ~/.local/bin. opencode's installer always installs into ~/.opencode/bin, so its script is
#    rewritten on the fly to install into ~/.local/bin; the build stops if the line it rewrites ever changes.

RUN curl -fsSL https://antigravity.google/cli/install.sh | bash
RUN curl -fsSL https://claude.ai/install.sh | bash
RUN curl -fsSL https://chatgpt.com/codex/install.sh | bash

RUN <<EOF
set -o errexit -o nounset -o pipefail
curl -fsSL https://opencode.ai/install -o /tmp/opencode-install.sh
grep -q '^INSTALL_DIR=\$HOME/\.opencode/bin$' /tmp/opencode-install.sh || {
    echo "opencode's installer no longer sets INSTALL_DIR=\$HOME/.opencode/bin; update this step" >&2
    exit 1
}
sed -i 's|^INSTALL_DIR=\$HOME/\.opencode/bin$|INSTALL_DIR=$HOME/.local/bin|' /tmp/opencode-install.sh
bash /tmp/opencode-install.sh
rm -f /tmp/opencode-install.sh
test -x "${HOME}/.local/bin/opencode"
EOF

# 5. Install DevLore, whose star the engineering handbook requires agents to use, with DevLore's own installer: lore,
#    star and writ, into ~/.local/bin, from DevLore's newest release, pre-releases included, each archive verified
#    against the release's checksums. No layer is given, so none is registered.

RUN curl --fail --silent --show-error --location \
        https://delightful-grass-0ac0a4c1e-develop.westus2.6.azurestaticapps.net/install.sh | bash

# 6. Install Start-AgentSession (static Go binary)

COPY --from=builder --chown=${USERNAME}:${USERNAME} /out/Start-AgentSession "${HOME}/.local/bin/Start-AgentSession"

# 7. Install the workstation commands from the layers, at their paths under the home directory: the Declare-BashScript
#    helper and the Set-Environment function it sources, from Home/common, and New-CodeWorkspace with its man page and
#    bash completion, from Home/common.Unix. They live outside this kit's build context, so make Build-Sandbox copies
#    them into staging/ first, laid out as they are under the home directory. Start-CodeTunnel is the kit's own.

COPY --chown=${USERNAME}:${USERNAME} staging/ "${HOME}/"
COPY --chown=${USERNAME}:${USERNAME} bin/Start-CodeTunnel "${HOME}/.local/bin/Start-CodeTunnel"
RUN chmod +x "${HOME}/.local/bin/New-CodeWorkspace" "${HOME}/.local/bin/Start-CodeTunnel"
