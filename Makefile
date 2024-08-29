BUILD_DIR = dist


all: clean compile

clean:
	rm -rf $(BUILD_DIR) build private_skypilot/build private_skypilot/dist

compile: clean
	cd private_skypilot && python3 setup.py bdist_wheel
	pyinstaller main.py -n adviser
	cp -R private_skypilot/build/lib/sky dist/adviser/_internal
	cp private_skypilot/dist/*.whl dist/adviser/_internal/sky
	rm -rf private_skypilot/dist