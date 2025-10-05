const form = document.querySelector("form");
const imgSources = document.querySelector(".imgSources");
const imgSourceAddBtn = document.querySelector(".addImgSource");

// Функция добавления нового поля для URL изображения
function addImgSourceFunc() {
    const imgSourceDiv = document.createElement("div");
    imgSourceDiv.classList.add("imgSource");

    const imgSource = document.createElement("input");
    imgSource.classList.add("img__source");
    imgSource.type = "text";
    imgSource.placeholder = "Enter IMG URL";

    const removeBtn = document.createElement("button");
    removeBtn.type = "button";
    removeBtn.textContent = "✖";
    removeBtn.addEventListener("click", () => imgSourceDiv.remove());

    imgSourceDiv.append(imgSource, removeBtn);
    imgSources.appendChild(imgSourceDiv);
}

imgSourceAddBtn.addEventListener("click", addImgSourceFunc);

// Простая проверка URL
function isValidUrl(url) {
    const pattern = /^(https?:\/\/[^\s]+)$/;
    return pattern.test(url);
}

// Обработчик отправки формы
form.addEventListener("submit", async (e) => {
    e.preventDefault();

    const product = document.querySelector("#product").value.trim();
    const size = document.querySelector("#size").value.trim();
    const color = document.querySelector("#color").value.trim();
    const description = document.querySelector("#description").value.trim();
    const currency = document.querySelector("#currency").value.trim();
    const priceNumber = document.querySelector("#price").value.trim();
    const price = precenumber + currency
    const images = [...document.querySelectorAll(".img__source")]
        .map(input => input.value.trim())
        .filter(src => src !== "");

    // Валидация
    if (!product) return alert("Выберите продукт!");
    if (!size) return alert("Введите размер!");
    if (!color) return alert("Введите цвет!");
    if (images.length === 0) return alert("Добавьте хотя бы один URL изображения!");
    for (let i = 0; i < images.length; i++) {
        if (!isValidUrl(images[i])) return alert(`Неверный URL изображения: ${images[i]}`);
    }

    try {
        const res = await fetch("http://localhost:5000/product/addProduct", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ name: product, size: Number(size), description: description, color, price: price, images })
        });

        if (!res.ok) {
            const text = await res.text();
            throw new Error(`Ошибка от сервера: ${res.status} - ${text}`);
        }

        const data = await res.json();
        console.log("Успех:", data);

        // Очистка формы
        form.reset();
        imgSources.innerHTML = `
            <div class="imgSource">
                <input type="text" class="img__source" placeholder="Enter IMG URL">
                <button type="button" class="addImgSource">+</button>
            </div>
        `;
        document.querySelector(".addImgSource").addEventListener("click", addImgSourceFunc);

    } catch (err) {
        console.error(err);
    }
});