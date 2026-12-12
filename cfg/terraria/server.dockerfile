FROM rcon:latest

# set DEBIAN_FRONTEND as an ARG so it only affects the image build environment
ARG DEBIAN_FRONTEND=noninteractive

ENV PATH="$PATH:/usr/games"

RUN apt-get update && apt-get install --yes \
	software-properties-common \
	locales \
	&& locale-gen en_US.UTF-8 \
	&& update-locale LANG=en_US.UTF-8

RUN apt-get update && apt-get install --yes \
	inotify-tools \
	jq \
	libcurl4 \
	unzip \
	vim \
	wget

RUN apt-get clean

ARG user_id
ARG user_name
ARG group_id
ARG group_name

RUN groupadd --gid $group_id $group_name \
	&& useradd --uid $user_id \
	--gid $group_id \
	--create-home \
	$user_name

USER $user_name
WORKDIR /home/$user_name

ARG game_port
EXPOSE $game_port/udp
