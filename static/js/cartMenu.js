import {addToCart} from "./cart.js"

const addToCartBtns = document.querySelectorAll("span.addToCart");
addToCartBtns.forEach(btn => {
  btn.addEventListener("click", () => {
    const productInput = btn.previousElementSibling;
    const qty = parseInt(productInput.value, 10);
    const id = productInput.dataset.id;
    console.log("id:", id, "qty:", qty);

    addToCart(id, qty);
  });
});