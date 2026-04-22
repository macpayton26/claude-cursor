FROM ubuntu:18.04

RUN apt-get update && apt-get install -y curl git build-essential python xz-utils

RUN curl -fsSL https://nodejs.org/dist/v14.21.3/node-v14.21.3-linux-x64.tar.xz \
    | tar -xJ -C /usr/local --strip-components=1

WORKDIR /repo

CMD ["/bin/bash"]