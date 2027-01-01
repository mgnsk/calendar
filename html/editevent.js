/* global EasyMDE */
/* global GeoSearch */
/* global $ */

document.addEventListener("DOMContentLoaded", () => {
  const el = document.querySelector('textarea[name="desc"]');

  // TODO: not used
  const cacheKeyInput = document.querySelector('[name="easymde_cache_key"]');

  if (!el || !cacheKeyInput) {
    return;
  }

  new EasyMDE({
    element: el,
    autoDownloadFontAwesome: false,
    autosave: {
      enabled: false,
      // delay: 1000,
      // uniqueId: cacheKeyInput.value,
    },
    forceSync: true,
    promptURLs: true,
    status: false,
    spellChecker: false,
    toolbar: [
      "bold",
      "italic",
      "strikethrough",
      "link",
      "|",
      "preview",
      "undo",
      "redo",
    ],
    previewRender: function (_, preview) {
      const form = document.getElementById("edit-form");
      if (!form) {
        console.error("Unable to find edit-form");
        return "Preview error";
      }

      (async function () {
        try {
          const response = await fetch("/preview", {
            method: "POST",
            headers: {
              "Content-Type": "application/x-www-form-urlencoded",
            },
            body: new URLSearchParams(new FormData(form)),
          });

          if (!response.ok || response.status !== 200) {
            throw new Error(
              `Preview failed: ${response.status} - ${response.statusText}`,
            );
          }

          const text = await response.text();

          preview.innerHTML = text;
        } catch (error) {
          console.error("Preview error:", error);
          preview.innerHTML = "Error loading preview";
        }
      })();
      return "Loading...";
    },
  });

  const osmTypes = { N: "node", W: "way", R: "relation" };
  const locationProvider = new GeoSearch.PhotonProvider({
    params: {
      limit: 5,
      // TODO: configure i18n in the calendar application.
      lang: "en",
    },
  });

  $('[name="location"]').autocomplete({
    source: function (request, response) {
      const query = request.term.trim();
      if (!query) {
        response([]);
        return;
      }

      $("#location-spinner").css("opacity", "1");

      return locationProvider
        .search({ query })
        .then(function (results) {
          response(results);
        })
        .catch(function (error) {
          response([]);
          alert(`Location search failed: ${error}`);
        })
        .finally(function () {
          $("#location-spinner").css("opacity", "0");
        });
    },
    select: function (_, ui) {
      const props = ui.item.raw.properties;
      document.querySelector('[name="osm_type"]').value =
        osmTypes[props.osm_type] || props.osm_type || "";
      document.querySelector('[name="osm_id"]').value = props.osm_id || 0;
      document.querySelector('[name="latitude"]').value = ui.item.y;
      document.querySelector('[name="longitude"]').value = ui.item.x;
    },
    delay: 1000,
    minLength: 3,
  });
});
