BUILD_DIR = dist

all: clean singlefile

clean:
	rm -rf $(BUILD_DIR) build private_skypilot/build private_skypilot/dist

singlefile: clean
	cd private_skypilot && python3 setup.py bdist_wheel
	pyinstaller -n adviser \
		-F \
		--collect-binaries private_skypilot/build/lib/sky \
		./main.py

file-and-dirs: clean singlefile
	cd private_skypilot && python3 setup.py bdist_wheel
	pyinstaller adviser.spec.file-and-dir
	cp -R private_skypilot/build/lib/sky dist/adviser/_internal
	cp private_skypilot/dist/*.whl dist/adviser/_internal/sky
	rm -rf private_skypilot/dist
