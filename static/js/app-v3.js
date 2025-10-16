(async function(){
  const langBtns = document.querySelectorAll('.lang-btn');
  const searchInput = document.getElementById('search');
  const filterInput = document.getElementById('filter');
  const list = document.getElementById('list');
  const modal = document.getElementById('modal');
  const closeModal = document.getElementById('close-modal');
  const cancelBtn = document.getElementById('cancel');
  const bookingForm = document.getElementById('booking-form');
  const lblName = document.getElementById('lbl-name');
  const lblEmail = document.getElementById('lbl-email');
  const lblPhone = document.getElementById('lbl-phone');
  const modalTitle = document.getElementById('modal-title');

  const artistModal = document.getElementById('artist-modal');
  const closeArtist = document.getElementById('close-artist-modal');
  const artistBody = document.getElementById('artist-modal-body');

  let lang = localStorage.getItem('lang') || 'ru';
  setActiveLang(lang);

  langBtns.forEach(b=> b.addEventListener('click', ()=> {
    lang = b.dataset.lang;
    localStorage.setItem('lang', lang);
    setActiveLang(lang);
    load();
  }));

  function setActiveLang(l){
    langBtns.forEach(b=> b.classList.toggle('active', b.dataset.lang === l));
  }

  searchInput.addEventListener('input', ()=> load());
  if(filterInput) filterInput.addEventListener('input', ()=> load());

  closeModal.addEventListener('click', hideModal);
  cancelBtn.addEventListener('click', hideModal);
  modal.addEventListener('click', (e)=> { if(e.target === modal) hideModal(); });

  closeArtist.addEventListener('click', ()=> hideArtist());
  artistModal.addEventListener('click', (e)=> { if(e.target === artistModal) hideArtist(); });

  bookingForm.addEventListener('submit', async (e)=>{
    e.preventDefault();
    const concertId = parseInt(document.getElementById('concertId').value,10);
    const name = document.getElementById('name').value.trim();
    const email = document.getElementById('email').value.trim();
    const phone = document.getElementById('phone').value.trim();
    const payload = {concertId, name, email, phone, lang};
    const res = await fetch('/api/buy', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(payload)});
    const j = await res.json();
    if(j && j.ok){
      // after reservation, offer to pay
      const pay = confirm((lang==='en'?'Proceed to payment?':'Перейти к оплате?'));
      if(pay){
        // create payment
        const createRes = await fetch('/create-payment', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({booking: j.booking})});
        const cp = await createRes.json();
        if(cp && cp.payment_url){
          // redirect to payment gateway (mock)
          window.location.href = cp.payment_url;
        } else {
          alert('Ошибка создания платежа');
        }
      } else {
        alert(j.message);
      }
      hideModal();
    } else {
      alert((j && j.message) || 'Ошибка брони');
    }
  });

  async function load(){
    const q = (searchInput.value || '').trim().toLowerCase();
    const f = (filterInput ? filterInput.value.trim().toLowerCase() : '');
    const res = await fetch('/api/concerts?lang='+lang);
    const data = await res.json();
    list.innerHTML = '';
    const filtered = data.filter(i=>{
      if(q && !(i.artist && i.artist.toLowerCase().includes(q) || i.city && i.city.toLowerCase().includes(q))) return false;
      if(f && !(i.city && i.city.toLowerCase().includes(f) || i.date && i.date.includes(f))) return false;
      return true;
    });
    for(const c of filtered){
      const el = renderCard(c);
      list.appendChild(el);
      requestAnimationFrame(()=> el.classList.add('appear'));
    }
  }

  function renderCard(c){
    const card = document.createElement('article');
    card.className = 'card';
    card.innerHTML = `
      <img class="thumb" src="${c.image}" alt="${c.artist}" />
      <div class="meta">
        <h3>${c.artist}</h3>
        <p class="city">📍 ${c.city}</p>
        <p class="venue">🏟 ${c.venue}</p>
        <p class="date">🗓 ${c.date}</p>
        <div class="actions">
          <button class="btn ghost details">Подробнее</button>
          <button class="btn primary buy">Купить</button>
        </div>
      </div>
    `;
    const buy = card.querySelector('.buy');
    buy.addEventListener('click', ()=> showModal(c.concertId, c.artist));
    const details = card.querySelector('.details');
    details.addEventListener('click', ()=> showArtist(c.artistId));
    return card;
  }

  async function showArtist(artistId){
    // fetch artist details and show in artist modal
    const res = await fetch('/api/artist/'+artistId+'?lang='+lang);
    if(!res.ok){ alert('Не удалось получить данные артиста'); return; }
    const a = await res.json();
    artistBody.innerHTML = `
      <div style="display:flex;gap:16px;align-items:center">
        <img src="${a.image}" style="width:180px;height:110px;object-fit:cover;border-radius:12px" alt="${a.name}" />
        <div>
          <h2 style="margin:0">${a.name}</h2>
          <p style="color:#9fb0c8">Участники: ${a.members.join(', ')}</p>
          <p style="margin-top:8px;color:#9fb0c8">Год начала: ${a.start_year}</p>
        </div>
      </div>
      <hr style="border:none;height:1px;background:rgba(255,255,255,0.03);margin:12px 0">
      <h3>Концерты</h3>
      <ul>${a.concerts.map(c=>`<li style="margin:8px 0">${c.city} — ${c.venue} (${c.date}) <button class="btn ghost" onclick="document.getElementById('modal').classList.remove('hidden'); document.getElementById('concertId').value=${c.id};"></button></li>`).join('')}</ul>
    `;
    artistModal.classList.remove('hidden');
  }

  function showModal(concertId, artistName){
    document.getElementById('concertId').value = concertId;
    modalTitle.textContent = (lang==='en'? 'Buy ticket for ' : (lang==='kk'? 'Билетті брондау: ' : 'Купить билет: ')) + artistName;
    if(lang==='en'){ lblName.textContent='Name'; lblEmail.textContent='Email'; lblPhone.textContent='Phone'; bookingForm.querySelector('.primary').textContent='Reserve'; }
    else if(lang==='kk'){ lblName.textContent='Аты'; lblEmail.textContent='Эл.почта'; lblPhone.textContent='Телефон'; bookingForm.querySelector('.primary').textContent='Брондау'; }
    else { lblName.textContent='Имя'; lblEmail.textContent='Email'; lblPhone.textContent='Телефон'; bookingForm.querySelector('.primary').textContent='Забронировать'; }
    modal.classList.remove('hidden');
  }

  function hideModal(){ modal.classList.add('hidden'); bookingForm.reset(); }
  function hideArtist(){ artistModal.classList.add('hidden'); artistBody.innerHTML = 'Loading...'; }

  // open modal if ?open=concertId
  const params = new URLSearchParams(window.location.search);
  if(params.has('open')) {
    const id = parseInt(params.get('open'),10);
    fetch('/api/concerts?lang='+lang).then(r=>r.json()).then(data=>{
      const c = data.find(x=>x.concertId===id);
      if(c) showModal(c.concertId, c.artist);
    });
  }

  await load();
})();
