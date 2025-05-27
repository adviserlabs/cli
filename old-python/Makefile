BUILD_DIR = dist

all: clean file-and-dir

clean:
	rm -rf $(BUILD_DIR) build private_skypilot/build private_skypilot/dist

# this probably doesn't work
singlefile: clean
	cd private_skypilot && python3 setup.py bdist_wheel
	pyinstaller -n adviser \
		-F \
		--collect-all private_skypilot/build/lib/sky \
		./main.py

# generates a directory which must be deployed
file-and-dir: clean
	cd private_skypilot && python3 setup.py bdist_wheel
	pyinstaller adviser.spec
	cp -R private_skypilot/build/lib/sky dist/adviser/_internal
	cp private_skypilot/dist/*.whl dist/adviser/_internal/sky
	rm -rf private_skypilot/dist

# creates a Linux container with adviser-cli
containercli:
	mkdir -p $(BUILD_DIR)
	cd private_skypilot && python3 setup.py bdist_wheel
	echo "FROM ubuntu:latest" > $(BUILD_DIR)/Dockerfile
	echo "VOLUME /root/.sky" >> $(BUILD_DIR)/Dockerfile
	echo "RUN apt update" >> $(BUILD_DIR)/Dockerfile
	echo "RUN apt upgrade -y" >> $(BUILD_DIR)/Dockerfile
	echo "RUN DEBIAN_FRONTEND=noninteractive  apt install -y ssh gcc musl-dev rsync" >> $(BUILD_DIR)/Dockerfile
	echo "RUN DEBIAN_FRONTEND=noninteractive  apt install -y python3 python3-pip python3-dev python3-venv" >> $(BUILD_DIR)/Dockerfile
	echo "WORKDIR /app" >> $(BUILD_DIR)/Dockerfile
	echo "COPY requirements.txt ." >> $(BUILD_DIR)/Dockerfile
	echo "COPY main.py ." >> $(BUILD_DIR)/Dockerfile
	echo "COPY commands/ ./commands/" >> $(BUILD_DIR)/Dockerfile
	echo "COPY utils/ ./utils/" >> $(BUILD_DIR)/Dockerfile
	echo "COPY argument_parser.py ." >> $(BUILD_DIR)/Dockerfile
	echo "COPY private_skypilot/ ./private_skypilot/" >> $(BUILD_DIR)/Dockerfile
	echo "RUN python3 -m venv venv" >> $(BUILD_DIR)/Dockerfile
	echo "RUN . venv/bin/activate && pip install --no-cache-dir -r requirements.txt" >> $(BUILD_DIR)/Dockerfile
	echo "RUN . venv/bin/activate && cd private_skypilot && pip install -e \".[aws]\"" >> $(BUILD_DIR)/Dockerfile
	echo "RUN echo 'alias adviser=\". /app/venv/bin/activate && python /app/main.py\"' >> ~/.bashrc" >> $(BUILD_DIR)/Dockerfile
	echo "RUN echo 'cd /app/homedir' >> ~/.bashrc" >> $(BUILD_DIR)/Dockerfile
	echo "RUN . venv/bin/activate && python ./main.py || true" >> $(BUILD_DIR)/Dockerfile
	echo "ENTRYPOINT [\"/usr/bin/bash\"]" >> $(BUILD_DIR)/Dockerfile
	cp -R private_skypilot $(BUILD_DIR)/
	cp -R commands $(BUILD_DIR)/
	cp -R utils $(BUILD_DIR)/
	cp main.py argument_parser.py requirements.txt $(BUILD_DIR)/
	docker build -t adviser-cli:latest $(BUILD_DIR)
	@echo "Container built successfully. Run with:"
	@echo "  docker run --hostname=vandyhack -v .:/app/homedir -it adviser-cli:latest"

