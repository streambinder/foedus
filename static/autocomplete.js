(() => {
  // ---------------------------------------------------------------
  // shared place search, also used by dashboard-features.js.
  // Photon answers fuzzy and address-shaped queries that Nominatim
  // misses; Nominatim covers named places Photon ranks low. Results
  // merge into { name, address, city, lat, lon } items. Queries that
  // mix a name with a location hint also run the anchored two-stage
  // search below; other short queries retry once without generic
  // venue words, so "parrocchia san clemente i papa" also tries
  // "san clemente papa".
  //
  // Search is two-phase: the plain provider results answer first and
  // the anchored search only upgrades them, never gates them. A
  // multi-step search that gates rendering reads as a broken field
  // for seconds, and a place the map data does not know (a car park
  // OpenStreetMap never mapped) makes the anchored chain fail slowly.
  // A result counts only when it carries the query's distinctive
  // token: a list of fuzzy matches on the venue word alone is an
  // honest empty state, not a hit from another region.
  // ---------------------------------------------------------------
  const GENERIC_TOKENS = new Set([
    "chiesa",
    "parrocchia",
    "basilica",
    "cattedrale",
    "santuario",
    "oratorio",
    "abbazia",
    "di",
    "de",
    "del",
    "dello",
    "della",
    "dei",
    "degli",
    "delle",
    "il",
    "lo",
    "la",
    "i",
    "gli",
    "le",
    "un",
    "uno",
    "una",
    "church",
    "the",
    "of",
  ]);

  // Venue-type words carry no distinctive information: the longest
  // token is usually the distinctive one ("colonnetta", not "villa"),
  // but a venue word can be the longest ("parcheggio" in "parcheggio
  // abbazia di s. maria di farfa") and then it promotes an unrelated
  // venue that happens to share it, a hotel car park in Marche for a
  // Farfa car park.
  const VENUE_TOKENS = new Set([
    "parcheggio",
    "parking",
    "villa",
    "hotel",
    "albergo",
    "agriturismo",
    "ristorante",
    "trattoria",
    "osteria",
    "pizzeria",
    "locanda",
  ]);

  // The token a result must carry to count as a match for this query:
  // the longest token once generic and venue words are out. Falls back
  // to the longest generic-stripped token, then to the longest token
  // of the query, so a query made only of venue words still matches.
  function distinctiveToken(query) {
    const stripped = tokenize(stripGeneric(query));
    const distinctive = stripped.filter((t) => !VENUE_TOKENS.has(t));
    const pool = distinctive.length ? distinctive : stripped;
    if (!pool.length) {
      return tokenize(query).reduce(
        (a, b) => (b.length > a.length ? b : a),
        "",
      );
    }
    return pool.reduce((a, b) => (b.length > a.length ? b : a));
  }

  function matchesDistinctive(item, query) {
    const token = distinctiveToken(query);
    if (!token) return true;
    return (
      tokenCoverage([token], item.name) === 1 ||
      tokenCoverage([token], item.address) === 1
    );
  }

  function normalizeNominatim(item) {
    const name =
      item.namedetails?.name || (item.display_name || "").split(",")[0] || "";
    let address = item.display_name || "";
    if (name && address.indexOf(name) === 0) {
      address = address.substring(name.length).replace(/^,\s*/, "");
    }
    const a = item.address || {};
    return {
      name: name,
      address: address,
      city: a.city || a.town || a.village || a.municipality || "",
      lat: item.lat || "",
      lon: item.lon || "",
    };
  }

  function normalizePhoton(feature) {
    const p = feature.properties || {};
    const coords = feature.geometry?.coordinates || [];
    const name =
      p.name || [p.street, p.city].filter(Boolean).join(" ") || p.city || "";
    const parts = [];
    const street = [p.street, p.housenumber].filter(Boolean).join(" ");
    if (street && street !== name) parts.push(street);
    const cityLine = [p.postcode, p.city || p.locality]
      .filter(Boolean)
      .join(" ");
    if (cityLine) parts.push(cityLine);
    if (p.state) parts.push(p.state);
    if (p.country) parts.push(p.country);
    return {
      name: name,
      address: parts.filter((part) => part !== name).join(", "),
      city: p.city || p.locality || "",
      lat: coords[1] != null ? String(coords[1]) : "",
      lon: coords[0] != null ? String(coords[0]) : "",
    };
  }

  function mergeResults(lists) {
    const seen = new Set();
    const merged = [];
    for (const list of lists) {
      for (const item of list) {
        if (!item.name && !item.address) continue;
        const key = `${item.name.toLowerCase()}@${item.lat ? Number(item.lat).toFixed(3) : ""},${item.lon ? Number(item.lon).toFixed(3) : ""}`;
        if (seen.has(key)) continue;
        seen.add(key);
        merged.push(item);
      }
    }
    return merged.slice(0, 8);
  }

  // Every provider fetch shares one timeout: a stalled request must
  // degrade to an empty result, never hang the whole search. Nominatim
  // takes the language as a query parameter; a custom Accept-Language
  // header makes the request non-simple, and the CORS preflight to
  // nominatim.openstreetmap.org is answered with a redirect, which
  // browsers treat as a failure, so the header silently disabled
  // Nominatim from every real browser.
  const FETCH_TIMEOUT_MS = 4000;

  function fetchJSON(url) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), FETCH_TIMEOUT_MS);
    return fetch(url, { signal: controller.signal })
      .then((res) => res.json())
      .finally(() => clearTimeout(timer));
  }

  function fetchNominatim(query) {
    const lang = document.documentElement.lang || "en";
    const url = `https://nominatim.openstreetmap.org/search?q=${encodeURIComponent(query)}&format=jsonv2&addressdetails=1&namedetails=1&limit=5&accept-language=${encodeURIComponent(lang)}`;
    return fetchJSON(url)
      .then((data) => data.map(normalizeNominatim))
      .catch(() => []);
  }

  function fetchPhoton(query) {
    const url = `https://photon.komoot.io/api/?q=${encodeURIComponent(query)}&limit=6`;
    return fetchJSON(url)
      .then((data) => (data.features || []).map(normalizePhoton))
      .catch(() => []);
  }

  function fetchProviders(query) {
    return Promise.all([fetchPhoton(query), fetchNominatim(query)]).then(
      ([photon, nominatim]) => mergeResults([photon, nominatim]),
    );
  }

  // A pasted pair of coordinates pins the place directly: no provider
  // knows every car park, and a "lat, lng" query sent to them as text
  // returns the nearest street, or nothing at all. Both parts need a
  // decimal point, so a half-typed pair never pins early; the value is
  // re-parsed on every keystroke, so the final value always wins.
  function parseCoordinates(raw) {
    const text = (raw || "").trim();
    const m =
      /^\(?\s*(-?\d+\.\d+)\s*,\s*(-?\d+\.\d+)\s*\)?$/.exec(text) ||
      /^\(?\s*(-?\d+\.\d+)\s+(-?\d+\.\d+)\s*\)?$/.exec(text);
    if (!m) return null;
    const lat = Number(m[1]);
    const lng = Number(m[2]);
    if (
      !Number.isFinite(lat) ||
      !Number.isFinite(lng) ||
      lat < -90 ||
      lat > 90 ||
      lng < -180 ||
      lng > 180 ||
      (lat === 0 && lng === 0)
    ) {
      return null;
    }
    return { lat: lat, lng: lng };
  }

  window.FoedusParseCoordinates = parseCoordinates;

  // A pasted Google Maps link carries the place directly: full links
  // parse locally, short links resolve through the dashboard because
  // the browser cannot follow their redirect under CORS.
  function parseMapsLink(raw) {
    let name = "";
    const placeMatch = raw.match(/\/place\/([^/]+)/);
    if (placeMatch) {
      try {
        name = decodeURIComponent(placeMatch[1]).replace(/\+/g, " ").trim();
      } catch {
        name = "";
      }
    }
    const pin = raw.match(/!3d(-?\d+(?:\.\d+)?)!4d(-?\d+(?:\.\d+)?)/);
    const at = raw.match(/@(-?\d+(?:\.\d+)?),(-?\d+(?:\.\d+)?)/);
    const m = pin || at;
    if (!m) return null;
    return { name: name, lat: m[1], lng: m[2] };
  }

  function mapsLinkOf(value) {
    let u;
    try {
      u = new URL(value);
    } catch {
      return null;
    }
    const host = u.hostname.toLowerCase();
    const short = host === "maps.app.goo.gl" || host === "goo.gl";
    const full =
      /(^|\.)google\.[a-z]{2,}(\.[a-z]{2})?$/.test(host) &&
      (u.pathname.includes("/maps") || u.pathname.includes("/place/"));
    if (!short && !full) return null;
    return { url: value, place: parseMapsLink(value) };
  }

  function resolveMapsLink(link) {
    if (link.place) {
      return Promise.resolve({
        name: link.place.name || "",
        lat: link.place.lat || "",
        lng: link.place.lng || "",
      });
    }
    return fetchJSON(
      "/dashboard/places/resolve?url=" + encodeURIComponent(link.url),
    ).then((res) => ({
      name: res.name || "",
      lat: String(res.lat || ""),
      lng: String(res.lng || ""),
    }));
  }

  window.FoedusParseMapsLink = parseMapsLink;
  window.FoedusMapsLinkOf = mapsLinkOf;
  window.FoedusResolveMapsLink = resolveMapsLink;

  function tokenize(text) {
    return text
      .toLowerCase()
      .replace(/[.,;:'"]/g, " ")
      .split(/\s+/)
      .filter((token) => token);
  }

  function stripGeneric(text) {
    return tokenize(text)
      .filter((token) => !GENERIC_TOKENS.has(token))
      .join(" ");
  }

  function relaxQuery(query) {
    const relaxed = stripGeneric(query);
    return relaxed && relaxed !== query.toLowerCase() ? relaxed : "";
  }

  function distanceKm(a, b) {
    const lat1 = Number(a.lat);
    const lon1 = Number(a.lon);
    const lat2 = Number(b.lat);
    const lon2 = Number(b.lon);
    if (!lat1 || !lon1 || !lat2 || !lon2) return Infinity;
    const rad = Math.PI / 180;
    const dLat = (lat2 - lat1) * rad;
    const dLon = (lon2 - lon1) * rad;
    const h =
      Math.sin(dLat / 2) ** 2 +
      Math.cos(lat1 * rad) * Math.cos(lat2 * rad) * Math.sin(dLon / 2) ** 2;
    return 2 * 6371 * Math.asin(Math.sqrt(h));
  }

  function fetchPhotonAnchor(hint) {
    const url = `https://photon.komoot.io/api/?q=${encodeURIComponent(hint)}&limit=1`;
    return fetchJSON(url)
      .then((data) => {
        const first = (data.features || []).map(normalizePhoton)[0];
        return first?.lat ? first : null;
      })
      .catch(() => null);
  }

  function fetchPhotonBiased(nameQuery, anchor) {
    const url = `https://photon.komoot.io/api/?q=${encodeURIComponent(nameQuery)}&lat=${anchor.lat}&lon=${anchor.lon}&zoom=16&location_bias_scale=0.1&limit=10`;
    return fetchJSON(url)
      .then((data) => (data.features || []).map(normalizePhoton))
      .catch(() => []);
  }

  function fetchNominatimBounded(nameQuery, anchor) {
    const lang = document.documentElement.lang || "en";
    const lat = Number(anchor.lat);
    const lon = Number(anchor.lon);
    const viewbox = `${(lon - 0.01).toFixed(6)},${(lat + 0.01).toFixed(6)},${(lon + 0.01).toFixed(6)},${(lat - 0.01).toFixed(6)}`;
    const url = `https://nominatim.openstreetmap.org/search?q=${encodeURIComponent(nameQuery)}&format=jsonv2&addressdetails=1&namedetails=1&limit=10&layer=poi&viewbox=${viewbox}&bounded=1&accept-language=${encodeURIComponent(lang)}`;
    return fetchJSON(url)
      .then((data) => data.map(normalizeNominatim))
      .catch(() => []);
  }

  // Two-stage decomposition, the pattern production geocoders use for
  // "name + location hint" queries: split candidates are generated at
  // token boundaries and the data validates them. The hint suffix is
  // geocoded to an anchor; the name prefix is then searched around the
  // anchor with each provider's native bias. A split counts only when
  // the biased search finds the name near its own anchor.
  function anchoredSearch(query) {
    const tokens = query.trim().split(/\s+/);
    if (tokens.length < 3) return Promise.resolve(null);
    const hintLens = [3, 2, 1].filter((n) => n < tokens.length);
    function attempt(idx) {
      if (idx >= hintLens.length) return Promise.resolve(null);
      const hintLen = hintLens[idx];
      const nameQuery = stripGeneric(
        tokens.slice(0, tokens.length - hintLen).join(" "),
      );
      const nameTokens = nameQuery ? nameQuery.split(" ").length : 0;
      // a lone name word pairs only with a lone hint word, otherwise
      // the split eats too much of the name ("chiesa largo val ...")
      if (!nameQuery || (nameTokens < 2 && hintLen > 1)) {
        return attempt(idx + 1);
      }
      const hint = tokens.slice(tokens.length - hintLen).join(" ");
      return fetchPhotonAnchor(hint).then((anchor) => {
        if (!anchor) return attempt(idx + 1);
        return fetchPhotonBiased(nameQuery, anchor).then((biased) => {
          const near = biased.filter((item) => distanceKm(item, anchor) <= 2);
          if (!near.length) return attempt(idx + 1);
          // the anchor validates only when a nearby result actually
          // matches the name: half the name tokens in the name, or the
          // whole name query in the address (an address-shaped query).
          // A token that appears only inside an address locality (a
          // district sharing the venue's name) must not validate a
          // wrong anchor.
          const nameTokens = tokenize(nameQuery);
          const validates = (item) =>
            tokenCoverage(nameTokens, item.name) >= 0.5 ||
            tokenCoverage(nameTokens, item.address) === 1;
          if (!near.some(validates)) return attempt(idx + 1);
          return fetchNominatimBounded(nameQuery, anchor).then((bounded) => ({
            anchor: anchor,
            items: mergeResults([
              bounded,
              biased.filter((item) => distanceKm(item, anchor) <= 25),
            ]),
          }));
        });
      });
    }
    return attempt(0);
  }

  function tokenCoverage(tokens, text) {
    if (!tokens.length) return 0;
    const words = tokenize(text);
    let hits = 0;
    for (const token of tokens) {
      const hit = words.some(
        (word) =>
          word === token ||
          (token.length >= 3 &&
            (word.startsWith(token) || token.startsWith(word))),
      );
      if (hit) hits++;
    }
    return hits / tokens.length;
  }

  function rankWithAnchor(items, query, anchor) {
    const tokens = tokenize(stripGeneric(query));
    const scored = items.map((item, idx) => {
      let score =
        2 * tokenCoverage(tokens, item.name) +
        tokenCoverage(tokens, item.address);
      const dist = distanceKm(item, anchor);
      if (dist <= 0.3) score += 1;
      else if (dist <= 2) score += 0.5;
      else if (dist <= 20) score += 0.25;
      return { item: item, idx: idx, score: score };
    });
    scored.sort((a, b) => b.score - a.score || a.idx - b.idx);
    return scored.map((entry) => entry.item).slice(0, 8);
  }

  // Plain-path ranking: name coverage weighs double, address coverage
  // single, and an item matching the distinctive token in its name
  // gets a bonus, because the distinctive token is usually the one
  // that identifies the place ("colonnetta", not "villa"). Ties keep
  // provider order.
  function rankByCoverage(items, query) {
    const tokens = tokenize(stripGeneric(query));
    if (!tokens.length || items.length < 2) return items;
    const longest =
      distinctiveToken(query) ||
      tokens.reduce((a, b) => (b.length > a.length ? b : a));
    const scored = items.map((item, idx) => {
      let score =
        2 * tokenCoverage(tokens, item.name) +
        tokenCoverage(tokens, item.address);
      if (tokenCoverage([longest], item.name) === 1) score += 0.5;
      return { item: item, idx: idx, score: score };
    });
    scored.sort((a, b) => b.score - a.score || a.idx - b.idx);
    return scored.map((entry) => entry.item);
  }

  // Last-resort relaxation for a query written the way people know a
  // place ("villa colonnetta giardini e roseti") when the map data
  // knows a shorter name ("colonnetta la memoria"): drop one trailing
  // token at a time. A step counts only when some result matches the
  // step's distinctive token, so fuzzy matches on the generic words
  // alone ("villa", "giardini") or on the venue word alone
  // ("parcheggio") never end the search early.
  function ladderSearch(query) {
    const tokens = tokenize(query);
    const steps = [];
    for (let n = tokens.length - 1; n >= 2; n--) {
      steps.push(tokens.slice(0, n));
    }
    function attempt(idx) {
      if (idx >= steps.length) return Promise.resolve([]);
      const step = steps[idx];
      const longest =
        distinctiveToken(step.join(" ")) ||
        step.reduce((a, b) => (b.length > a.length ? b : a));
      return fetchProviders(step.join(" ")).then((items) => {
        const accepted = items.filter(
          (item) => tokenCoverage([longest], item.name) === 1,
        );
        if (accepted.length) return rankByCoverage(accepted, query);
        return attempt(idx + 1);
      });
    }
    return attempt(0);
  }

  // Two-phase search. The plain provider results answer first through
  // onUpdate; the anchored search only upgrades them, with a budget,
  // and the ladder only runs when the plain results carry nothing
  // distinctive. When nothing carries the distinctive token the
  // answer is an empty list, not the fuzzy junk the providers
  // returned. Callers render from onUpdate; the promise resolves with
  // the final list.
  function searchPlaces(query, onUpdate) {
    const keyOf = (items) =>
      items.map((i) => `${i.name}@${i.lat},${i.lon}`).join("|");
    let notifiedKey = null;
    function notify(items) {
      if (typeof onUpdate !== "function") return;
      const key = keyOf(items);
      if (key === notifiedKey) return;
      notifiedKey = key;
      onUpdate(items);
    }
    const plain = fetchProviders(query).then((items) => {
      const relaxed = relaxQuery(query);
      const merged =
        items.length >= 3 || !relaxed
          ? Promise.resolve(items)
          : fetchProviders(relaxed).then((more) => mergeResults([items, more]));
      return merged.then((all) => rankByCoverage(all, query));
    });
    return plain.then((ranked) => {
      const good = ranked.filter((item) => matchesDistinctive(item, query));
      if (good.length) notify(good);
      // the anchored search is an upgrade, not a gate: a slow provider
      // must not hold the answer hostage while it fails to validate
      const anchored = Promise.race([
        anchoredSearch(query),
        new Promise((resolve) => setTimeout(() => resolve(null), 2500)),
      ]);
      return anchored.then((anch) => {
        if (anch) {
          const pool = mergeResults([anch.items, good]);
          const final = rankWithAnchor(pool, query, anch.anchor);
          notify(final);
          return final;
        }
        if (good.length) return good;
        return ladderSearch(query).then((found) => {
          if (!found.length) {
            notify([]);
            return [];
          }
          const final = rankByCoverage(
            mergeResults([found, ranked]).filter((item) =>
              matchesDistinctive(item, query),
            ),
            query,
          );
          notify(final);
          return final;
        });
      });
    });
  }

  window.FoedusSearchPlaces = searchPlaces;

  // localized "no results" label: the dashboard renders it as a data
  // attribute on each dropdown; fall back to any dropdown on the page
  function noResultsLabel(dropdown) {
    if (dropdown.dataset.noResultsLabel) return dropdown.dataset.noResultsLabel;
    const any = document.querySelector(
      ".autocomplete-dropdown[data-no-results-label]",
    );
    return any ? any.dataset.noResultsLabel : "No place found with that name";
  }

  window.FoedusNoResultsLabel = noResultsLabel;

  // localized "searching" label: same data-attribute pattern as the
  // no-results label, so the template owns the wording
  function searchingLabel(dropdown) {
    if (dropdown.dataset.searchingLabel) return dropdown.dataset.searchingLabel;
    const any = document.querySelector(
      ".autocomplete-dropdown[data-searching-label]",
    );
    return any ? any.dataset.searchingLabel : "Searching…";
  }

  // placeholder row shown while a search runs: a multi-step search can
  // take seconds, and a silent field reads as a broken one
  function renderSearching(dropdown) {
    dropdown.innerHTML = "";
    const div = document.createElement("div");
    div.className = "autocomplete-no-results autocomplete-searching";
    div.textContent = searchingLabel(dropdown);
    dropdown.appendChild(div);
    dropdown.classList.remove("hidden");
  }

  window.FoedusSearchingLabel = searchingLabel;
  window.FoedusRenderSearching = renderSearching;

  function initAutocomplete(config) {
    const input = document.getElementById(config.inputId);
    const dropdown = document.getElementById(config.dropdownId);
    const nameHidden = document.getElementById(config.nameHiddenId);
    const addressHidden = document.getElementById(config.addressHiddenId);
    const cityHidden = document.getElementById(config.cityHiddenId);
    const latHidden = config.latHiddenId
      ? document.getElementById(config.latHiddenId)
      : null;
    const lngHidden = config.lngHiddenId
      ? document.getElementById(config.lngHiddenId)
      : null;
    const coordsDisplay = config.coordsDisplayId
      ? document.getElementById(config.coordsDisplayId)
      : null;
    // the combined coordinates box is display-only: the hidden fields
    // above still carry the values the form submits
    function setCoords(lat, lng) {
      const latText = lat === undefined || lat === null ? "" : String(lat);
      const lngText = lng === undefined || lng === null ? "" : String(lng);
      if (latHidden) latHidden.value = latText;
      if (lngHidden) lngHidden.value = lngText;
      if (coordsDisplay) {
        coordsDisplay.value =
          latText && lngText ? `${latText}, ${lngText}` : "";
      }
    }
    if (!input || !dropdown || !nameHidden || !addressHidden) return;

    let debounceTimer = null;
    let activeIndex = -1;
    let results = [];
    let searchSeq = 0;
    function clearSelection() {
      nameHidden.value = "";
      addressHidden.value = "";
      if (cityHidden) cityHidden.value = "";
      setCoords("", "");
    }

    function hide() {
      searchSeq++;
      dropdown.classList.add("hidden");
      dropdown.innerHTML = "";
      activeIndex = -1;
      results = [];
    }

    function render(items) {
      results = items;
      activeIndex = -1;
      dropdown.innerHTML = "";
      if (items.length === 0) {
        const div = document.createElement("div");
        div.className = "autocomplete-no-results";
        div.textContent = noResultsLabel(dropdown);
        dropdown.appendChild(div);
        dropdown.classList.remove("hidden");
        return;
      }
      items.forEach((item, idx) => {
        const div = document.createElement("div");
        div.innerHTML =
          '<span style="font-weight:500;color:var(--charcoal-dark)">' +
          escapeHtml(item.name) +
          "</span>" +
          (item.address
            ? '<br><span style="font-size:var(--fs-xs);color:var(--sage-dark)">' +
              escapeHtml(item.address) +
              "</span>"
            : "");
        div.addEventListener("mousedown", (e) => {
          e.preventDefault();
          select(idx);
        });
        dropdown.appendChild(div);
      });
      dropdown.classList.remove("hidden");
    }

    function highlight(idx) {
      const children = dropdown.children;
      for (let i = 0; i < children.length; i++) {
        children[i].style.background = i === idx ? "var(--ivory-deep)" : "";
      }
      activeIndex = idx;
    }

    function select(idx) {
      const item = results[idx];
      if (!item) return;
      nameHidden.value = item.name;
      addressHidden.value = item.address;
      if (cityHidden) cityHidden.value = item.city;
      // providers return coordinates as strings; capture them for venues
      // that pin on the parking map (ceremony/reception)
      setCoords(item.lat || "", item.lon || "");
      input.value = item.name + (item.address ? `, ${item.address}` : "");
      hide();
    }

    function escapeHtml(str) {
      const div = document.createElement("div");
      div.appendChild(document.createTextNode(str));
      return div.innerHTML;
    }

    function search(query) {
      const seq = ++searchSeq;
      results = [];
      activeIndex = -1;
      renderSearching(dropdown);
      window
        .FoedusSearchPlaces(query, (items) => {
          if (seq === searchSeq) render(items);
        })
        .catch(() => {
          // the dropdown must always answer, even on a total failure:
          // silence reads as a broken field, the empty state does not
          if (seq === searchSeq) render([]);
        });
    }

    // a pasted google maps link carries the place directly: full links
    // parse locally, short links resolve through the dashboard because
    // the browser cannot follow their redirect under CORS
    async function importMapsLink(link) {
      const seq = ++searchSeq;
      renderSearching(dropdown);
      try {
        const place = await resolveMapsLink(link);
        if (seq !== searchSeq) return;
        nameHidden.value = place.name;
        addressHidden.value = "";
        if (cityHidden) cityHidden.value = "";
        setCoords(place.lat, place.lng);
        input.value =
          place.name ||
          (place.lat && place.lng ? `${place.lat}, ${place.lng}` : "");
        hide();
      } catch {
        if (seq !== searchSeq) return;
        render([]);
      }
    }

    // pasted coordinates pin the venue directly, with no provider
    // round-trip: the combined coordinates box beside the search
    // box shows the pinned values
    function applyCoordinates(coords) {
      clearTimeout(debounceTimer);
      nameHidden.value = "";
      addressHidden.value = "";
      if (cityHidden) cityHidden.value = "";
      setCoords(coords.lat, coords.lng);
      hide();
    }

    input.addEventListener("input", () => {
      const link = mapsLinkOf(input.value.trim());
      const coords = parseCoordinates(input.value.trim());
      if (!input.value.trim()) {
        // an emptied field clears the venue altogether
        clearSelection();
      } else if (coords) {
        applyCoordinates(coords);
        return;
      } else if (!link) {
        // the field mirrors what the admin sees: the text before the
        // first comma is the name the public pages show, the rest is
        // the address behind the directions link. The map data may
        // know a venue by a locality name while everyone knows it by
        // its commercial name, and a venue can be entered in full by
        // hand together with the coordinate fields below it.
        const comma = input.value.indexOf(",");
        nameHidden.value = (
          comma === -1 ? input.value : input.value.slice(0, comma)
        ).trim();
        addressHidden.value =
          comma === -1 ? "" : input.value.slice(comma + 1).trim();
      }
      clearTimeout(debounceTimer);
      const q = input.value.trim();
      if (q.length < 3) {
        hide();
        return;
      }
      debounceTimer = setTimeout(() => {
        if (link) {
          importMapsLink(link);
        } else {
          search(q);
        }
      }, 350);
    });

    input.addEventListener("keydown", (e) => {
      if (results.length === 0) return;
      if (e.key === "ArrowDown") {
        e.preventDefault();
        highlight(Math.min(activeIndex + 1, results.length - 1));
      } else if (e.key === "ArrowUp") {
        e.preventDefault();
        highlight(Math.max(activeIndex - 1, 0));
      } else if (e.key === "Enter" && activeIndex >= 0) {
        e.preventDefault();
        select(activeIndex);
      } else if (e.key === "Escape") {
        hide();
      }
    });

    input.addEventListener("blur", () => {
      setTimeout(hide, 200);
    });

    document.addEventListener("click", (e) => {
      if (!input.contains(e.target) && !dropdown.contains(e.target)) {
        hide();
      }
    });
  }

  initAutocomplete({
    inputId: "ceremony-input",
    dropdownId: "ceremony-dropdown",
    nameHiddenId: "ceremony-address-hidden",
    addressHiddenId: "ceremony-location-hidden",
    cityHiddenId: "ceremony-city-hidden",
    latHiddenId: "ceremony-lat",
    lngHiddenId: "ceremony-lng",
    coordsDisplayId: "ceremony-coords",
  });
  initAutocomplete({
    inputId: "reception-input",
    dropdownId: "reception-dropdown",
    nameHiddenId: "reception-address-hidden",
    addressHiddenId: "reception-location-hidden",
    cityHiddenId: "reception-city-hidden",
    latHiddenId: "reception-lat",
    lngHiddenId: "reception-lng",
    coordsDisplayId: "reception-coords",
  });
})();
