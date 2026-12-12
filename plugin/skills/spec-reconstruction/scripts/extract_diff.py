import argparse
from fnmatch import fnmatchcase
import os
from pathlib import PurePosixPath
import subprocess
import sys


SOURCE_SUFFIXES = {".go", ".py", ".rs", ".ts", ".rb"}
EXCLUDED_DIRECTORIES = {"__tests__", "test", "tests", "testdata", "spec", "specs", "docs", "logs"}
EXCLUDED_FILENAMES = (
    "test_*.py",
    "*_test.py",
    "conftest.py",
    "*_test.rs",
    "*_test.go",
    "*.test.*",
    "*.spec.*",
    "*_spec.rb",
    "*_test.rb",
)
EXCLUDED_SUFFIXES = {".log", ".md", ".rst"}
DIFF_OPTIONS = (
    "--patch",
    "--no-renames",
    "--no-ext-diff",
    "--no-textconv",
    "--no-color",
    "--submodule=short",
)


def repo_path(value):
    path = PurePosixPath(value)
    if path.is_absolute() or ".." in path.parts or not path.parts:
        raise argparse.ArgumentTypeError("use a repository-relative file path")
    return path.as_posix()


def excluded(path):
    return (
        any(part in EXCLUDED_DIRECTORIES for part in path.parts[:-1])
        or path.suffix in EXCLUDED_SUFFIXES
        or any(fnmatchcase(path.name, pattern) for pattern in EXCLUDED_FILENAMES)
    )


def git(*args, cwd=None, allowed_codes=(0,)):
    result = subprocess.run(["git", *args], cwd=cwd, stdout=subprocess.PIPE)
    if result.returncode not in allowed_codes:
        raise subprocess.CalledProcessError(result.returncode, result.args)
    return result.stdout


def pathspecs(path):
    # A literal Git pathspec also matches descendants of a directory of that name.
    return f":(top,literal){path}", f":(top,literal,exclude){path}/"


def notify(parser, message):
    # 標準出力は復元役に渡る。標準エラーが閉じていると print は標準出力へ書くので、通知できないときは何も出力せずに失敗させる。
    if sys.stderr is None:
        parser.exit(1)
    print(f"{parser.prog}: {message}", file=sys.stderr)


def main():
    parser = argparse.ArgumentParser(description="Extract only the approved paths from a Git diff.")
    parser.add_argument("base", help="Git baseline revision")
    parser.add_argument("--target", help="Git target revision (default: working tree)")
    parser.add_argument("--path", action="append", default=[], type=repo_path, help="in-scope source file")
    parser.add_argument("--include", action="append", default=[], type=repo_path, help="additional in-scope file")
    parser.add_argument("--context", type=int, default=3, help="unchanged lines around each change (default: 3)")
    args = parser.parse_args()
    if args.context < 0:
        parser.error("--context must be nonnegative")
    diff_options = (*DIFF_OPTIONS, f"--unified={args.context}")

    # 指定されたのに出力へ入らないパスは、標準エラーでメイン側に知らせる。
    additional = set(args.include)
    paths = []
    unsupported = []
    for filename in dict.fromkeys(args.path + args.include):
        path = PurePosixPath(filename)
        if excluded(path):
            notify(parser, f"除外規則（テスト・文書・ログ）に該当するため出力しない: {filename!r}")
        elif path.suffix in SOURCE_SUFFIXES or filename in additional:
            paths.append(filename)
        else:
            unsupported.append(filename)
    if unsupported:
        parser.error(
            f"--path が受け付ける拡張子は {' '.join(sorted(SOURCE_SUFFIXES))} だけ。"
            f"対象に含めるなら --include で渡す: {', '.join(map(repr, unsupported))}"
        )
    if not paths:
        parser.error("no allowed paths; supply --path or --include")

    try:
        root = os.fsdecode(git("rev-parse", "--show-toplevel").removesuffix(b"\n"))
        revisions = [
            git("rev-parse", "--verify", "--end-of-options", f"{revision}^{{tree}}", cwd=root)
            .decode("ascii")
            .strip()
            for revision in [args.base, args.target]
            if revision is not None
        ]
        untracked = set()
        if args.target is None:
            untracked = set(git("ls-files", "--others", "--exclude-standard", "-z", cwd=root).split(b"\0"))

        patches = []
        for path in paths:
            patch = git("diff", *diff_options, *revisions, "--", *pathspecs(path), cwd=root)
            if os.fsencode(path) in untracked:
                if patch:
                    parser.error(f"{path!r} has both tracked changes and an untracked copy; use --target")
                patch = git(
                    "diff", *diff_options, "--no-index", "--", os.devnull, path,
                    cwd=root, allowed_codes=(0, 1),
                )
            if not patch:
                notify(parser, f"差分を取得できなかったため出力しない: {path!r}")
            patches.append(patch)
    except subprocess.CalledProcessError as error:
        parser.exit(1, f"Git failed with exit code {error.returncode}\n")

    if not any(patches):
        parser.error("no diff for the allowed paths")
    sys.stdout.buffer.writelines(patches)


if __name__ == "__main__":
    main()
