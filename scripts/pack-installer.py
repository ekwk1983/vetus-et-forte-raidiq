"""Packs the guild installer into an encrypted 7z archive for a public download.

    python scripts/pack-installer.py            (needs: pip install py7zr)

The installer carries the guild's raider invite, so it may only be published encrypted. The archive uses
AES-256 and hides the file names too. The password is read from archive-password.local.txt (never committed);
when the file is missing a new password is written there. Nothing secret is printed.
Writes out/release/RaidIQ-Setup-<version>.7z and prints its SHA-256 and the installer's.
"""
import hashlib, pathlib, re, secrets, sys
import py7zr

root = pathlib.Path(__file__).resolve().parent.parent
version = re.search(r'^const Version = "(.*)"$', (root / "internal/companion/companion.go").read_text(encoding="utf-8"), re.M).group(1)
installer = root / "bin" / f"RaidIQ-Setup-{version}.exe"
if not installer.exists():
    sys.exit(f"{installer} is missing: run scripts/build-installer.sh first")

secret = root / "archive-password.local.txt"
if not secret.exists():
    words = "-".join(secrets.token_hex(3) for _ in range(4))
    secret.write_text(words + "\n", encoding="utf-8")
    print(f"new password written to {secret.name}")
password = secret.read_text(encoding="utf-8").strip()
if len(password) < 12:
    sys.exit(f"the password in {secret.name} is shorter than 12 characters")

out = root / "out" / "release" / f"RaidIQ-Setup-{version}.7z"
out.parent.mkdir(parents=True, exist_ok=True)
out.unlink(missing_ok=True)
filters = [{"id": py7zr.FILTER_COPY}, {"id": py7zr.FILTER_CRYPTO_AES256_SHA256}]  # the installer is already compressed
with py7zr.SevenZipFile(out, "w", password=password, header_encryption=True, filters=filters) as archive:
    archive.write(installer, installer.name)

# It must open with the password, give back the same file, and not open without it.
want = hashlib.sha256(installer.read_bytes()).hexdigest()
with py7zr.SevenZipFile(out, "r", password=password) as archive:
    names = archive.getnames()
    import tempfile
    with tempfile.TemporaryDirectory() as tmp:
        archive.extractall(tmp)
        got = hashlib.sha256((pathlib.Path(tmp) / installer.name).read_bytes()).hexdigest()
if names != [installer.name] or got != want:
    sys.exit("the archive does not give back the installer")
try:
    with py7zr.SevenZipFile(out, "r") as archive:
        archive.getnames()
    sys.exit("the archive opens without a password")
except SystemExit:
    raise
except Exception:
    pass
if installer.name.encode() in out.read_bytes() or b"RIQ1-" in out.read_bytes():
    sys.exit("the archive shows a file name or an invite in clear")

print(f"{out.relative_to(root).as_posix()}  {out.stat().st_size} bytes")
print(f"SHA-256 archive    {hashlib.sha256(out.read_bytes()).hexdigest()}")
print(f"SHA-256 installer  {want}")
