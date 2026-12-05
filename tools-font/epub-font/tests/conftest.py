import pytest


@pytest.fixture(autouse=True)
def _isolated_font_cache(tmp_path_factory, monkeypatch):
    """Tests never touch the user's real subset cache; each test starts empty."""
    monkeypatch.setenv("EPUB_FONT_CACHE", str(tmp_path_factory.mktemp("font-cache")))
