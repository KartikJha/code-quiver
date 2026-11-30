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

if [ $go_present = 0 ]; then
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
	
	if [ $go_install_success = 0 ]; then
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



