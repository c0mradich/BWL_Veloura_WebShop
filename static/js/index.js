const hamburger = document.querySelector('.hamburger');
const menu = document.querySelector('.side-menu');

const klammottenData = ["Jogginghose", "Pullover", "Sweatshirt", "T-Shirt"];
const klamotten = {
  "Jogginghose": {
    imgSource: "https://www.value-clothing.de/cdn/shop/files/vorne.png?v=1716470136&width=2048",
    name: "Jogginghose"
  },
  "Pullover": {
    name: "Pullover",
    imgSource: "https://www.mode-zauber.de/cdn/shop/files/lieberosa.jpg?v=1719134893&width=1946"
  },
  "Sweatshirt": {
    name: "Sweatshirt",
    imgSource: "https://static.nike.com/a/images/t_PDP_936_v1/f_auto,q_auto:eco/d35a18f3-d613-4426-b4fd-46f9d174414d/M+NSW+CLUB+OS+FLC+CREW.png"
  },
  "T-Shirt": {
    name: "T-Shirt",
    imgSource: "https://static.nike.com/a/images/t_PDP_1728_v1/f_auto,q_auto:eco/3faa12a1-e568-4fc8-8924-1e1705aad704/W+NSW+CLUB+SS+TEE.png"
  }
};

try{
  const mainMenu = document.querySelector('.Topics');
  Object.values(klamotten).forEach((x) => {
  const div = document.createElement("div");
  div.classList.add("card"); // добавим класс для стилей

  const img = document.createElement("img");
  img.src = x.imgSource;
  div.appendChild(img);

  const span = document.createElement("span");
  span.innerHTML = `<a href='/products/${x.name}'>${x.name}</a>`;
  div.appendChild(span);

  mainMenu.appendChild(div);
});

}catch(err){
  console.log("index.js: ", err)
}
const asideMenu = document.querySelector('.side-menu ul');

// создаем пункты бокового меню
const mainPageLink = document.createElement("li")
mainPageLink.innerHTML = "<a href='/'>Veloura</a>"
asideMenu.appendChild(mainPageLink)

const cart = document.createElement("li")
cart.innerHTML = `<a href='/cart'>Cart</a>`
asideMenu.appendChild(cart)

klammottenData.forEach((x) => {
    const li = document.createElement('li');
    li.innerHTML = `<a href='/products/${x}'>${x}</a>`;
    asideMenu.appendChild(li);
});

hamburger.addEventListener('click', () => {
  menu.classList.toggle('open');
});
document.addEventListener('keydown', (event) => {
  if (event.key === "Escape") {
    if (menu.classList.contains('open')) {
      menu.classList.remove('open');
    }
  }
});