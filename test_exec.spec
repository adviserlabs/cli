# -*- mode: python ; coding: utf-8 -*-

block_cipher = None

def get_all_submodules(folder_path):
    import os
    module_list = []
    for root, dirs, files in os.walk(folder_path):
        for file in files:
            if file.endswith('.py'):
                module_path = os.path.relpath(os.path.join(root, file), folder_path)
                module_name = module_path.replace(os.sep, '.').replace('.py', '')
                module_list.append(module_name)
    return module_list

# Adjust 'path_to_sky_package' to the correct path where the 'sky' package is located
sky_modules = get_all_submodules('/Users/timmy/Documents/research 2024/cli/private-skypilot/sky')

a = Analysis(
    ['test_exec.py'],
    pathex=['/Users/timmy/Documents/research 2024/cli', '/Users/timmy/Documents/research 2024/cli/private-skypilot/sky'],  # Update this to the path where test_exec.py is located
    binaries=[],
    datas=[('/Users/timmy/Documents/research 2024/cli/private-skypilot/sky/templates/*.j2', 'templates')],  # Adjust as needed for any data files
    hiddenimports=sky_modules,
    hookspath=[],
    hooksconfig={},
    runtime_hooks=[],
    excludes=[],
    noarchive=False,
    optimize=0,
)

pyz = PYZ(a.pure)

exe = EXE(
    pyz,
    a.scripts,
    a.binaries,
    a.datas,
    [],
    name='test_exec',
    debug=False,
    bootloader_ignore_signals=False,
    strip=False,
    upx=True,
    upx_exclude=[],
    runtime_tmpdir=None,
    console=True,
    disable_windowed_traceback=False,
    argv_emulation=False,
    target_arch=None,
    codesign_identity=None,
    entitlements_file=None,
)