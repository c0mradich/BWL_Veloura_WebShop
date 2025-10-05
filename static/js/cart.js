// Ключ, под которым будем хранить корзину
export const CART_KEY = "cart";

try {
  const cartRemover = document.querySelector(".delete");
  if (cartRemover) {
    cartRemover.addEventListener("click", clearCart);
  } else {
    console.log("Элемент .delete не найден — кнопка очистки не работает на этой странице");
  }
} catch (err) {
  console.log("Ошибка при инициализации кнопки очистки:", err);
}

// Получить корзину
export function getCart() {
  try {
    return JSON.parse(localStorage.getItem(CART_KEY) || "[]");
  } catch (err) {
    console.log("Ошибка при получении корзины:", err);
    return [];
  }
}

// Сохранить корзину
export function saveCart(cart) {
  try {
    localStorage.setItem(CART_KEY, JSON.stringify(cart));
  } catch (err) {
    console.log("Ошибка при сохранении корзины:", err);
  }
}

// Добавить товар
export function addToCart(productId, qty = 1) {
  try {
    const cart = getCart();
    const item = cart.find(p => p.id === productId);

    if (item) {
      item.qty += qty;
    } else {
      cart.push({ id: productId, qty });
    }

    saveCart(cart);
  } catch (err) {
    console.log("Ошибка при добавлении в корзину:", err);
  }
}

// Удалить товар
export function removeFromCart(productId) {
  try {
    let cart = getCart() || [];
    cart = cart.filter(p => Number(p.id) !== Number(productId));
    saveCart(cart);
    renderCart();
  } catch (err) {
    console.log("Ошибка при удалении из корзины:", err);
  }
}

// Очистить корзину
export function clearCart() {
  try {
    localStorage.removeItem(CART_KEY);
    renderCart();
  } catch (err) {
    console.log("Ошибка при очистке корзины:", err);
  }
}

// Получить данные о товарах с сервера
async function getProductData() {
  try {
    const Data = getCart();
    console.log("LocalStorage:", Data);

    if (!Data.length) {
      return null;
    }

    const idArr = Data.map(x => Number(x.id));
    const idQTY = Data.map(x => Number(x.qty));

    const res = await fetch("http://localhost:5000/GetProductData", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(idArr),
    });

    const result = await res.json();
    if (!result) {
      return null;
    }

    result.forEach((item, i) => {
      item.qty = idQTY[i];
    });

    return result;
  } catch (err) {
    console.log("Ошибка при получении данных с сервера:", err);
    return null;
  }
}

// Рендер корзины
async function renderCart() {
  try {
    const mainContainer = document.querySelector(".cartContainerItems");
    if (!mainContainer) {
      console.log("Элемент .cartContainerItems не найден — пропускаем рендер корзины");
      return;
    }

    mainContainer.innerHTML = "";

    const data = await getProductData();

    if (!data || !data.length) {
      console.log("Корзина пуста");
      const emptyMsg = document.createElement("div");
      emptyMsg.textContent = "Корзина пуста 🛒";
      emptyMsg.style.textAlign = "center";
      emptyMsg.style.padding = "20px";
      emptyMsg.style.color = "#555";
      mainContainer.appendChild(emptyMsg);
      return;
    }

    data.forEach(item => {
      try {
        const div = document.createElement("div");
        const itemDesc = document.createElement("div");
        const divCount = document.createElement("div");
        const divName = document.createElement("span");
        const divColor = document.createElement("span");
        const divSize = document.createElement("span");
        const divManage = document.createElement("div");
        const divBuy = document.createElement("span");
        const divRemove = document.createElement("span");

        div.classList.add("cartItem");
        divCount.classList.add("cartItemCount");
        itemDesc.classList.add("cartItemDesc");
        divName.classList.add("cartItemName");
        divColor.classList.add("cartItemColor");
        divSize.classList.add("cartItemSize");
        divManage.classList.add("cartItemsManager");
        divRemove.classList.add("cartItemRemove");
        divBuy.classList.add("cartItemBuy");

        divName.textContent = item.name;
        divColor.textContent = `Color: ${item.color}`;
        divSize.textContent = `Size: ${item.size}`;
        divBuy.textContent = "Buy | 🛒";
        divRemove.textContent = "Remove | 🗑️";
        divCount.textContent = `Count: ${item.qty}`;

        divRemove.dataset.id = item.id;
        divRemove.addEventListener("click", (e) =>
          removeFromCart(Number(e.currentTarget.dataset.id))
        );

        itemDesc.append(divName, divCount, divColor, divSize);
        divManage.append(divRemove, divBuy);
        div.append(itemDesc, divManage);
        mainContainer.appendChild(div);
      } catch (err) {
        console.log("Ошибка при рендере элемента корзины:", err);
      }
    });
  } catch (err) {
    console.log("Ошибка при рендере корзины:", err);
  }
}

renderCart();