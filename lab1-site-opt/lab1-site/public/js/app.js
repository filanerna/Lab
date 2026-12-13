'use strict';

// Небольшой скрипт корзины вместо тяжёлой неиспользуемой библиотеки.
document.addEventListener('DOMContentLoaded', () => {
  const cartStatus = document.getElementById('cart-status');
  const addButtons = document.querySelectorAll('.add');
  let cartCount = 0;

  addButtons.forEach((button) => {
    button.addEventListener('click', () => {
      cartCount += 1;
      const productName = button.dataset.product || 'Товар';
      cartStatus.textContent = `В корзине: ${cartCount} товаров. Добавлен товар: ${productName}.`;
    });
  });

  setTimeout(() => {
    const promoSlot = document.getElementById('promo-slot');

    promoSlot.innerHTML = `
        <div class="promo">
            Специальное предложение! Скидка на кофе 15%
        </div>
    `;
  }, 1000);
});
