#!/bin/bash
# This script sets up robogun

# Workaround until process foreground run pausing script if fixed
sudo apt remove curl
sudo apt remove copyq
sudo apt remove nodejs
sudo npm remove -g large-stopwatch
sudo docker container stop flowplan
sudo apt remove docker.io

# Update apt repositories

sudo apt update
sudo apt update

I="INFO:"	
S="SUCCESS:"
F="FAIL:"

# check and install curl

echo 'Checking curl: \n'

curl > /dev/null

curl_present=$?

if [ $curl_present = 0 ]; then
	echo "$S curl exists :) \n"
else
	echo "$I Installing curl... \n"
	sudo apt install curl
	curl_install_success=$?
	if [ $curl_install_success = 0 ]; then
		echo "$S curl installed... \n"
	else
		echo "$F Failed to install curl :( \n"
	fi
fi

# check and install curl

echo 'Checking wget: \n'

wget > /dev/null

wget_present=$?

if [ $wget_present = 0 ]; then
	echo "$S wget exists :) \n"
else
	echo "$I Installing wget... \n"
	sudo apt install wget
	wget_install_success=$?
	if [ $wget_install_success = 0 ]; then
		echo "$S wget installed... \n"
	else
		echo "$F Failed to install wget :( \n"
	fi
fi


# check and install openssh-client

echo 'Checking openssh-client: \n'

ssh-keygen > /dev/null

openssh_present=$?

if [ $openssh_present = 0 ]; then
    echo "$S openssh-client exists :) \n"
else
    echo "$I Installing openssh-client... \n"
    sudo apt install openssh-client
    openssh_install_success=$?
    if [ $openssh_install_success = 0 ]; then
        echo "$S openssh-client installed... \n"
    else
        echo "$F Failed to install openssh-client :( \n"
    fi
fi

# check and install copyq

echo 'Checking copyq: \n'

copyq > /dev/null

copyq_present=$?

if [ $copyq_present = 0 ]; then
	echo "$S copyq exists :) \n"
else
	echo "$I Installing copyq... \n"
	sudo apt install copyq
	copyq_install_success=$?
	if [ $copyq_install_success = 0 ]; then
		echo "$S Copyq installed... \n"
	else
		echo "$F Failed to install copyq :( \n"
	fi
fi

# install and check tmux

echo 'Checking tmux: \n'

tmux > /dev/null

tmux_present=$?

if [ $tmux_present = 0 ]; then
	echo "$S Tmux exists :) \n"
else
	echo "$I Installing tmux... \n"
	sudo apt install tmux
	tmux_install_success=$?
	if [ $tmux_install_success = 0 ]; then
		echo "$S Tmux installed... \n"
	else
		echo "$F Failed to install tmux :( \n"
	fi
fi

# TODO: tmux install script formatting is not correct need to fix
# TODO: script launches tmux if it is found, that shouldn't be the behaviour
# TODO: the installed tmux is not allowing pone size adjustment via mouse ??

# check and install nodejs

node_present=$(node > /dev/null)

if [ $node_present = 0 ]; then
	echo "node exists :) \nChecking npm..."
else
	sudo apt install nodejs
	node_install_success=$?
	
	if [ $node_install_success = 0 ]; then
		echo "$S node installed... \n"
	else
		echo "$F Failed to install node :("
	fi
fi

# TODO: node install script formatting is not correct need to fix
# TODO: script launches node if it is found and blocks the install, that shouldn't be the behaviour

# check and install npm

npm > /dev/null
	
npm_present=$?

if [ $npm_present = 0 ]; then
	echo "npm exists :) \n"
else
	echo "$I Installing npm... \n"
	sudo apt install npm
	npm_install_success=$?
	
	if [ $npm_install_success = 0 ]; then
		echo "$S npm installed... \n"
	else
		echo "$F Failed to install npm :(, exiting install script as other deps need it"
		exit 1
	fi
fi

# install large-stopwatch

stopwatch > /dev/null

stopwatch_present=$?

if [ $stopwatch_present = 0 ]; then
	echo "$S stopwatch exists :) \n"
else
	echo "$I Installing stopwatch... \n"
	sudo npm i -g large-stopwatch
	stopwatch_install_success=$?
	if [ $stopwatch_install_success = 0 ]; then
		echo "$S stopwatch installed... \n"
	else
		echo "$F Failed to install stopwatch :( \n"
	fi
fi

# check and install docker

docker > /dev/null
	
docker_present=$?

if [ $docker_present = 0 ]; then
	echo "docker exists :) \n"
else
	echo "$I Installing docker... \n"
	sudo apt install docker.io
	docker_install_success=$?
	
	if [ $docker_install_success = 0 ]; then
		echo "$S docker installed... \n"
	else
		echo "$F Failed to install docker :(, exiting install script as it blocks other deps"
		exit 1
	fi
fi

# fetch flowplan and start it

sudo docker run -d --name flowplan -p 3000:3000 -v flowplan:/app/data -e APP_URL=http://localhost:3000 ghcr.io/yannicschuller/flowplan:latest

# check and install ollama

ollama > /dev/null
	
ollama_present=$?

if [ $ollama_present = 0 ]; then
	echo "$S ollama exists :) \n"
else
	echo "$I Installing ollama... \n"
	curl -fsSL https://ollama.com/install.sh | sh
	ollama_install_success=$?
	
	if [ $ollama_install_success = 0 ]; then
		echo "$S ollama installed... \n"
	else
		echo "$F Failed to install ollama :(, exiting install script as it blocks other deps"
		exit 1
	fi
fi	

# check and install golang

go > /dev/null
	
go_present=$?

if [ $go_present = 2 ]; then
	echo "$S go exists :) \n"
else
	echo "$I Installing go... \n"
	
	wget https://go.dev/dl/go1.27.4.linux-amd64.tar.gz
	tar xzvf ./go1.27.4.linux-amd64.tar.gz
	rm -rf ./go1.27.4.linux-amd64.tar.gz
	sudo mv go /usr/local/bin
	echo "export PATH=$PATH:/usr/local/bin/go/bin" >> ~/.bashrc
	go > /dev/null
	
	go_install_success=$?
	
	if [ $go_install_success = 2 ]; then
		echo "$S go installed... \n"
	else
		echo "$F Failed to install go :(, exiting install script as it blocks other deps"
		exit 1
	fi
fi

# downloading the go gzipped tarball via cURL is failing as -O is creating some html file instead of downloading the tarball

# bash configuration
# bandwidth check CLI tool
# per process network usage analysis

# Setup SSH keys environment variable defaults:
#   SSH_KEY_TYPE    — default: ed25519
#   SSH_KEY_PATH    — default: ~/.ssh/id_ed25519
#   SSH_KEY_COMMENT — default: ${USER}@$(hostname)
setup_ssh_keys() {
    local ssh_dir="${HOME}/.ssh"
    local key_path="${SSH_KEY_PATH:-${ssh_dir}/id_ed25519}"
    local key_comment="${SSH_KEY_COMMENT:-${USER}@$(hostname)}"
    local key_type="${SSH_KEY_TYPE:-ed25519}"

    echo "$I Setting up SSH keys... \n"

    # Ensure ~/.ssh/ exists with correct permissions
    if [ ! -d "$ssh_dir" ]; then
        mkdir -p "$ssh_dir"
        chmod 700 "$ssh_dir"
        echo "$S Created $ssh_dir with 700 permissions \n"
    else
        chmod 700 "$ssh_dir"
        echo "$S $ssh_dir exists with 700 permissions \n"
    fi

    # Generate key if missing
    if [ ! -f "$key_path" ]; then
        echo "$I Generating SSH key at $key_path... \n"
        ssh-keygen -t "$key_type" -C "$key_comment" -f "$key_path" -N "" -q
        if [ $? = 0 ]; then
            echo "$S SSH key generated successfully \n"
        else
            echo "$F Failed to generate SSH key :( \n"
            return 1
        fi
    else
        echo "$S SSH key already exists at $key_path, skipping generation \n"
    fi

    # Harden permissions on key files
    chmod 600 "$key_path"
    chmod 644 "${key_path}.pub"
    echo "$S Permissions hardened: private key 600, public key 644 \n"

    # Add github.com to known_hosts (idempotent)
    if ! grep -q "github.com" "$ssh_dir/known_hosts" 2>/dev/null; then
        echo "$I Adding github.com to known_hosts... \n"
        ssh-keyscan github.com >> "$ssh_dir/known_hosts" 2>/dev/null
        echo "$S github.com added to known_hosts \n"
    else
        echo "$S github.com already in known_hosts \n"
    fi

    # Print public key with instructions
    echo ""
    echo "============================================================"
    echo "Your SSH public key (copy this and add it to GitHub):"
    echo "============================================================"
    cat "${key_path}.pub"
    echo "============================================================"
    echo ""
    echo "Add the above public key to your GitHub account:"
    echo "  https://github.com/settings/keys"
    echo ""
    echo "Then verify connectivity with:"
    echo "  ssh -T git@github.com"
    echo ""

    # Optional connectivity check (non-fatal)
    ssh -T git@github.com || true

    # Optional: register key with GitHub via gh CLI if available
    if command -v gh > /dev/null 2>&1; then
        echo "$I gh CLI found. Registering SSH key with GitHub... \n"
        gh ssh-key add "${key_path}.pub" || echo "$F Failed to register key via gh :( \n"
    fi

    echo "$S SSH setup complete \n"
}

setup_ssh_keys



