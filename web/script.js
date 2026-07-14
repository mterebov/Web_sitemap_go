const languagesCandC = ["En","Es","It","De","Pt","Ru","Fr"];
const languagesTranslation = [
    "Az","En","Ar","El","He","Es","It","Kk","Ky","Zhcn","Ko",
    "De","Pl","Pt","Ru","Tt","Tr","Tk","Uz","Uk","Fi","Fr",
    "Cv","Et","Ja"
];

const sitemapType = document.getElementById("sitemap_type");
const languagesDiv = document.getElementById("languages");
const form = document.getElementById("upload-form");
const result = document.getElementById("result");
const downloadLink = document.getElementById("download-link");
const submitBtn = document.getElementById("submit-btn");

function renderLanguages() {
    languagesDiv.innerHTML = "";

    if (sitemapType.value === "conjugation_and_declension") {
        const select = document.createElement("select");
        select.name = "lang_from";

        languagesCandC.forEach(l => {
            select.innerHTML += `<option value="${l}">${l}</option>`;
        });

        languagesDiv.append("Язык:", select);
    } else {
        const from = document.createElement("select");
        const to = document.createElement("select");
        from.name = "lang_from";
        to.name = "lang_to";

        languagesTranslation.forEach(l => {
            from.innerHTML += `<option value="${l}">${l}</option>`;
            to.innerHTML += `<option value="${l}">${l}</option>`;
        });

        languagesDiv.append("Из:", from, "В:", to);
    }
}

sitemapType.addEventListener("change", renderLanguages);
renderLanguages();

// --- фильтры (расширенные настройки) ---
const filterNames = [
    "to_lower", "remove_bad_symbols", "limit_words",
    "replace_dash", "sort_lines"
];
const limitWords = document.getElementById("limit_words");
const maxWords = document.getElementById("max_words");

limitWords.addEventListener("change", () => {
    maxWords.disabled = !limitWords.checked;
});

form.addEventListener("submit", async (e) => {
    e.preventDefault();
    result.classList.add("hidden");

    const formData = new FormData(form);

    // невыбранные чекбоксы не попадают в FormData —
    // отправляем явные true/false для каждого фильтра
    filterNames.forEach(name => {
        formData.set(name, form.elements[name].checked);
    });

    if (
        formData.get("sitemap_type") === "translation" &&
        formData.get("lang_from") === formData.get("lang_to")
    ) {
        alert("Языки не могут быть одинаковыми");
        return;
    }

    submitBtn.disabled = true;
    submitBtn.textContent = "Генерация...";

    const resp = await fetch("/api/getter", {
        method: "POST",
        body: formData
    });

    submitBtn.disabled = false;
    submitBtn.textContent = "Создать sitemap";

    if (!resp.ok) {
        alert("Ошибка генерации");
        return;
    }

    const data = await resp.json();
    downloadLink.href = data.download_url;
    result.classList.remove("hidden");
});
