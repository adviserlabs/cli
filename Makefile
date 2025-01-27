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

