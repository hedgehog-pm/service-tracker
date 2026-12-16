import subprocess
from pathlib import Path

from mkdocs.structure.files import File


def on_files(files, config):
    root = Path(config.config_file_path).parent
    api = root / "api/server"
    common = api / "common"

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

        content = subprocess.run(
            [
                "go", "run", "github.com/speakeasy-api/openapi/cmd/openapi@v1.24.0",
                "overlay", "apply", str(common / "overlay.yaml"), str(spec),
            ],
            cwd=root,
            stdout=subprocess.PIPE,
            check=True,
        ).stdout
        files.append(File.generated(config, path, content=content))

    return files
