import subprocess
from pathlib import Path

from mkdocs.structure.files import File


def on_files(files, config):
    root = Path(config.config_file_path).parent
    api = root / "api/server"
    common = api / "common"

    modules = []
    for spec in sorted(api.rglob("openapi.yaml")):
        path = spec.relative_to(root).as_posix()
        if spec.parent in (api, common):
            files.append(
                File(
                    path=path,
                    src_dir=str(root),
                    dest_dir=config.site_dir,
                    use_directory_urls=config.use_directory_urls,
                )
            )
            continue

        modules.append(path)

    specs = subprocess.run(
        ["go", "run", "./cmd/docs", *modules],
        cwd=root,
        stdout=subprocess.PIPE,
        check=True,
    ).stdout.splitlines()
    for path, content in zip(modules, specs, strict=True):
        files.append(File.generated(config, path, content=content))

    return files
