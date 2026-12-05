"""Validate reference files and the resolved Compose configurations."""

import json
import os
from pathlib import Path
import re
import subprocess
from urllib.parse import urlsplit
from xml.etree import ElementTree

import yaml


ROOT = Path(__file__).resolve().parents[1]
COMPOSE = ["docker", "compose", "--env-file", ".env.example", "-f", "compose.yaml"]


class UniqueKeysLoader(yaml.SafeLoader):
    """Reject duplicate explicit keys while allowing YAML anchor overrides."""

    def flatten_mapping(self, node):
        keys = set()
        for key, _ in node.value:
            if key.value in keys:
                raise ValueError(f"Duplicate YAML key {key.value!r} at {key.start_mark}")
            keys.add(key.value)
        super().flatten_mapping(node)


def resolved(*overlays, **settings):
    commands = COMPOSE.copy()
    for overlay in overlays:
        commands.extend(["-f", overlay])
    return json.loads(subprocess.check_output(
        [*commands, "config", "--format", "json"], text=True,
        env={**os.environ, **settings},
    ))


def verify_compose():
    base = resolved()
    defaults = resolved("compose.standalone.yaml")
    apps = {"glance", "freshrss", "rss-bridge", "rsshub", "redis"}
    assert set(base["services"]) == apps
    assert set(defaults["services"]) == apps | {"caddy"}

    for name, service in defaults["services"].items():
        assert re.fullmatch(r".+:v?\d+(?:[.-][\w]+)+(?:@sha256:[0-9a-f]{64})?", service["image"]), name
        assert service["platform"] == "linux/amd64", name
        assert not service.get("privileged") and not service.get("network_mode"), name
        assert not any("sock" in str(mount) for mount in service.get("volumes", [])), name
        assert "healthcheck" in service and "mem_limit" in service, name
        if name != "caddy":
            assert not service.get("ports"), name
    assert not any(s.get("ports") for s in base["services"].values())
    caddy_ports = defaults["services"]["caddy"]["ports"]
    assert len(caddy_ports) == 2
    assert all(port["host_ip"] == "127.0.0.1" for port in caddy_ports)

    for name in ["rss-bridge", "rsshub", "redis"]:
        networks = defaults["services"][name]["networks"]
        assert all(defaults["networks"][n].get("internal") for n in networks), name
    assert {name for name, service in base["services"].items() if "cache" in service["networks"]} == {"rsshub", "redis"}

    persistent_mounts = {
        mount["target"] for mount in base["services"]["freshrss"]["volumes"]
        if mount["type"] == "volume"
    }
    assert persistent_mounts == {"/var/www/FreshRSS/data", "/var/www/FreshRSS/extensions"}

    localized = resolved(
        "compose.standalone.yaml", AWARENESS_LOCALE="nb", AWARENESS_TZ="America/New_York",
        AWARENESS_FRESHRSS_HOST="reader.localhost", AWARENESS_FRESHRSS_PORT="9081",
    )["services"]["glance"]
    assert localized["environment"]["TZ"] == "America/New_York"
    assert localized["environment"]["FRESHRSS_URL"] == "http://reader.localhost:9081"
    assert any(mount["source"].endswith("/config/glance/nb") for mount in localized["volumes"])
    nynorsk = resolved("compose.standalone.yaml", AWARENESS_LOCALE="nn")["services"]["glance"]
    assert any(mount["source"].endswith("/config/glance/nn") for mount in nynorsk["volumes"])

    generators = ["-f", "compose.generators.yaml"]
    without_key = subprocess.run(
        [*COMPOSE, *generators, "config", "--quiet"],
        env={**os.environ, "AWARENESS_RSSHUB_ACCESS_KEY": ""},
        text=True, capture_output=True,
    )
    assert without_key.returncode != 0 and "AWARENESS_RSSHUB_ACCESS_KEY" in without_key.stderr
    enabled = resolved("compose.generators.yaml", AWARENESS_RSSHUB_ACCESS_KEY="test-fixture")
    assert set(enabled["services"]["rsshub"]["networks"]) == {"observations", "cache", "hub-egress"}
    assert set(enabled["services"]["rss-bridge"]["networks"]) == {"observations", "bridge-egress"}
    assert not any(s.get("ports") for s in enabled["services"].values())
    assert not Path("config/rss-bridge/whitelist.txt").read_text().strip()


def verify_engine_compose():
    command = ["docker", "compose", "--env-file", ".env.example", "--profile", "engine", "-f", "compose.yaml", "config", "--format", "json"]
    config = json.loads(subprocess.check_output(command, text=True))
    service = config["services"]["awareness-engine"]
    assert service["profiles"] == ["engine"]
    assert not service.get("ports") and not service.get("privileged")
    assert service["user"] == "65532:65532" and service["read_only"]
    assert "no-new-privileges:true" in service["security_opt"]
    assert service["cap_drop"] == ["ALL"]
    assert "observations" in service["networks"] and config["networks"]["observations"]["internal"]
    assert not any("sock" in str(mount) for mount in service.get("volumes", []))
    mounts = service["volumes"]
    assert any(m["type"] == "volume" and m["target"] == "/var/lib/awareness" for m in mounts)
    assert int(service["mem_limit"]) == 256 * 1024 * 1024 and service["cpus"] == 0.5
    assert "caddy" not in config["services"]
    engine_config = yaml.load((ROOT / "config/engine.yaml").read_text(), Loader=UniqueKeysLoader)
    assert engine_config["network_access"] == {"mode": "disabled", "allowed_hosts": []}
    assert engine_config["sources"]["enabled"] == []


def verify_dashboard_and_packs():
    pages = {
        "en": ["Today", "News", "Local", "Business", "Technology", "Operational status", "Norway", "Sirdal", "Church", "Business awareness"],
        "nb": ["I dag", "Nyheter", "Lokalt", "Næringsliv", "Teknologi", "Driftsstatus", "Norge", "Sirdal", "Kirke", "Næringsliv"],
        "nn": ["I dag", "Nyhende", "Lokalt", "Næringsliv", "Teknologi", "Driftsstatus", "Norge", "Sirdal", "Kyrkje", "Næringsliv"],
    }
    slugs = ["today", "news", "local", "business", "technology", "status", "norway", "sirdal", "church", "business-awareness"]
    feeds_by_locale = {}
    starter_feeds_by_locale = {}
    norway_pack = yaml.load(Path("packs/starter/norway.yaml").read_text(), Loader=UniqueKeysLoader)
    original_business_pack = yaml.load(Path("packs/starter/business.yaml").read_text(), Loader=UniqueKeysLoader)
    it_pack = yaml.load(Path("packs/starter/it.yaml").read_text(), Loader=UniqueKeysLoader)
    starter_packs = [original_business_pack, it_pack, norway_pack]
    sirdal_pack = yaml.load(Path("packs/starter/sirdal.yaml").read_text(), Loader=UniqueKeysLoader)
    church_pack = yaml.load(Path("packs/starter/church.yaml").read_text(), Loader=UniqueKeysLoader)
    freshness_notices = {
        "en": "Freshness is unconfirmed", "nb": "Aktualitet er ikke bekreftet",
        "nn": "Aktualitet er ikkje stadfesta",
    }
    for locale, names in pages.items():
        dashboard = yaml.load(Path(f"config/glance/{locale}/glance.yml").read_text(), Loader=UniqueKeysLoader)
        assert [page["name"] for page in dashboard["pages"]] == names
        assert [page["slug"] for page in dashboard["pages"]] == slugs
        widgets = [widget for page in dashboard["pages"] for col in page["columns"] for widget in col["widgets"]]
        feeds = [feed for widget in widgets for feed in widget.get("feeds", [])]
        assert all(feed["title"] and urlsplit(feed["url"]).scheme == "https" for feed in feeds)
        assert any(widget.get("timezones", [{}])[0].get("timezone") == "${TZ}" for widget in widgets)
        feeds_by_locale[locale] = {feed["url"] for feed in feeds}
        starter_feeds_by_locale[locale] = {
            source.get("localized_urls", {}).get(locale, source["url"])
            for pack in starter_packs for source in pack["sources"] if source["type"] == "rss"
        }
        norway = next(page for page in dashboard["pages"] if page["slug"] == "norway")
        norway_widgets = [widget for col in norway["columns"] for widget in col["widgets"]]
        norway_feed_widgets = [widget for widget in norway_widgets if widget["type"] == "rss"]
        pack_feeds = {
            item.get("localized_urls", {}).get(locale, item["url"])
            for item in norway_pack["sources"] if item["type"] == "rss"
        }
        assert {feed["url"] for widget in norway_feed_widgets for feed in widget["feeds"]} == pack_feeds
        assert all(widget["css-class"] == "norway-feed" and widget["preserve-order"] for widget in norway_feed_widgets)
        assert dashboard["theme"]["custom-css-file"] == "/assets/norway.css"
        css = Path(f"config/glance/{locale}/assets/norway.css").read_text()
        assert ".norway-feed .list-horizontal-text > li:first-child" in css and "display: none;" in css
        assert freshness_notices[locale] in norway["head-widgets"][0]["source"]
        bookmarks = {
            link["url"] for widget in norway_widgets if widget["type"] == "bookmarks"
            for group in widget["groups"] for link in group["links"]
        }
        assert {item["url"] for item in norway_pack["sources"] if item["type"] == "manual-link"} <= bookmarks

        church = next(page for page in dashboard["pages"] if page["slug"] == "church")
        church_widgets = [widget for col in church["columns"] for widget in col["widgets"]]
        church_links = {
            link["url"]: link["title"] for widget in church_widgets for group in widget["groups"]
            for link in group["links"]
        }
        assert set(church_links) == {item["url"] for item in church_pack["sources"]}
        assert all(item["type"] == "manual-link" and item["verification"]["status"] == "verified"
                   for item in church_pack["sources"])
        assert all(church_links[item["url"]] == item["name"][locale]
                   for item in church_pack["sources"])
        freshness = church["head-widgets"][0]["source"]
        assert {"en": "does not measure freshness", "nb": "måler ikke aktualitet",
                "nn": "måler ikkje aktualitet"}[locale] in freshness
        if locale == "nn":
            assert [widget["title"] for widget in church_widgets][:8] == [
                "Nytt frå kyrkja", "Bispedømet", "Administrasjon og regelverk",
                "Kyrkjekalender", "Kurs og konferansar", "Tilskot og søknadsfristar",
                "Frivillig arbeid", "Digitalisering og tryggleik"]

        business_pack = yaml.load(Path("packs/starter/releases/business-0.1.1.yaml").read_text(), Loader=UniqueKeysLoader)
        business = next(page for page in dashboard["pages"] if page["slug"] == "business-awareness")
        business_widgets = [widget for col in business["columns"] for widget in col["widgets"]]
        business_feeds = [feed for widget in business_widgets if widget["type"] == "rss" for feed in widget["feeds"]]
        expected_business_feeds = {
            item.get("localized_urls", {}).get(locale, item["url"]): item["name"][locale]
            for item in business_pack["sources"] if item["type"] == "rss"
        }
        assert {feed["url"]: feed["title"] for feed in business_feeds} == expected_business_feeds
        business_links = [link for widget in business_widgets if widget["type"] == "bookmarks"
                          for group in widget["groups"] for link in group["links"]]
        expected_business_links = {item["url"]: item["name"][locale] for item in business_pack["sources"]
                                   if item["type"] == "manual-link"}
        assert len(business_links) == len(expected_business_links)
        assert {link["url"]: link["title"] for link in business_links} == expected_business_links
        notice = business["head-widgets"][0]["source"].lower()
        assert {"en": "stale feed", "nb": "gammal straum", "nn": "gammal straum"}[locale] in notice
        assert {"en": "bookmarks do not measure freshness", "nb": "bokmerke måler ikkje aktualitet",
                "nn": "bokmerke måler ikkje aktualitet"}[locale] in notice
        assert any(widget["type"] == "rss" for widget in business_widgets)
        assert all(widget["type"] in {"rss", "bookmarks"} for widget in business_widgets)
        for section in business_pack["dashboard_sections"]:
            categories = set(section["categories"])
            if any(item["type"] in {"rss", "atom"} and item["category"] in categories
                   for item in business_pack["sources"]):
                assert any(widget["type"] == "rss" and widget["title"].startswith(section["name"][locale])
                           for widget in business_widgets)
            if any(item["type"] == "manual-link" and item["category"] in categories
                   for item in business_pack["sources"]):
                assert any(widget["type"] == "bookmarks" and widget["title"].startswith(section["name"][locale])
                           for widget in business_widgets)

        sirdal = next(page for page in dashboard["pages"] if page["slug"] == "sirdal")
        widget_order = [section["name"][locale] for section in sirdal_pack["dashboard_sections"]]
        sirdal_widgets = [widget for col in sirdal["columns"] for widget in col["widgets"]]
        assert [widget["title"] for widget in sirdal_widgets] == widget_order
        assert all(widget["type"] == "bookmarks" for widget in sirdal_widgets)
        localities = ["Tonstad", "Tjørhom", "Sinnes", "Suleskard", "Øvre Sirdal"]
        assert all(name in sirdal["head-widgets"][0]["source"] for name in localities)
        expected_links = {
            item.get("localized_urls", {}).get(locale, item["url"]): item["name"][locale]
            for item in sirdal_pack["sources"]
        }
        links = [
            (item["url"], item["title"]) for widget in sirdal_widgets
            for group in widget["groups"] for item in group["links"]
        ]
        assert len(links) == len(expected_links) and dict(links) == expected_links

    opml = ElementTree.parse("packs/starter.opml").getroot()
    assert opml.tag == "opml" and opml.get("version") == "2.0" and opml.findtext("head/title")
    packs = opml.findall("body/outline")
    assert [pack.attrib["text"] for pack in packs] == ["Næringsliv", "IT", "Norge"]
    subscriptions = [feed for pack in packs for feed in pack.findall("outline")]
    urls = {feed.attrib["xmlUrl"] for feed in subscriptions}
    assert len(urls) == len(subscriptions) and urls == starter_feeds_by_locale["nb"]
    assert all(pack.findall("outline") for pack in packs)
    for feed in subscriptions:
        assert feed.get("type") == "rss" and feed.get("text")
        for attr in ("xmlUrl", "htmlUrl"):
            url = urlsplit(feed.attrib[attr])
            assert url.scheme == "https" and url.hostname and not url.username and not url.password


if __name__ == "__main__":
    os.chdir(ROOT)
    for path in [*ROOT.glob("compose*.yaml"), *ROOT.glob("config/glance/*/*.yml"),
                 *ROOT.glob(".github/workflows/*.yml")]:
        yaml.load(path.read_text(), Loader=UniqueKeysLoader)
    verify_compose()
    verify_engine_compose()
    verify_dashboard_and_packs()
    print("Compose topology and engine isolation, YAML, all three locales, and OPML passed.")
