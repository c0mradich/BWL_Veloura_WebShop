const alertBox = document.getElementById('alertBox');
const clearBtn = document.querySelector('.delete'); // твоя кнопка "Clear cart"
const cancelBtn = alertBox.querySelector('.cancel');

clearBtn.addEventListener('click', () => {
  alertBox.classList.add('active');
});

cancelBtn.addEventListener('click', () => {
  alertBox.classList.remove('active');
});
