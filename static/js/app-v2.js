(async function(){
  const langSel = document.getElementById('lang');
  const searchEl = document.getElementById('search');
  const tpl = document.getElementById('card-tpl');
  const list = document.getElementById('list');
  const modal = document.getElementById('modal');
  const closeModal = document.getElementById('close-modal');
  const bookingForm = document.getElementById('booking-form');
  const modalTitle = document.getElementById('modal-title');
  const lblName = document.getElementById('lbl-name');
  const lblEmail = document.getElementById('lbl-email');
  const lblPhone = document.getElementById('lbl-phone');

  let lang = localStorage.getItem('lang') || 'ru';
  langSel.value = lang;
  langSel.addEventListener('change', ()=>{lang = langSel.value; localStorage.setItem('lang', lang); load();});
  searchEl.addEventListener('input', ()=> load());

  closeModal.addEventListener('click', ()=> hideModal());
  modal.addEventListener('click', (e)=> { if(e.target === modal) hideModal(); });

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
      alert(j.message);
      hideModal();
    } else {
      alert('Ошибка: ' + (j && j.message ? j.message : 'ошибка'));
    }
  });

  function showModal(concertId, artistName){
    document.getElementById('concertId').value = concertId;
    modalTitle.textContent = (lang==='en'? 'Buy ticket for ' : (lang==='kk'? 'Билетті брондау: ' : 'Купить билет: ')) + artistName;
    // labels
    if(lang==='en'){ lblName.textContent='Name'; lblEmail.textContent='Email'; lblPhone.textContent='Phone'; bookingForm.querySelector('.submit').textContent='Reserve'; }
    else if(lang==='kk'){ lblName.textContent='Аты'; lblEmail.textContent='Эл.почта'; lblPhone.textContent='Телефон'; bookingForm.querySelector('.submit').textContent='Брондау'; }
    else { lblName.textContent='Имя'; lblEmail.textContent='Email'; lblPhone.textContent='Телефон'; bookingForm.querySelector('.submit').textContent='Забронировать'; }
    modal.classList.remove('hidden');
  }
  function hideModal(){ modal.classList.add('hidden'); bookingForm.reset(); }

  async function load(){
    const q = searchEl.value.trim().toLowerCase();
    const res = await fetch('/api/concerts?lang='+lang);
    const data = await res.json();
    list.innerHTML = '';
    const filtered = data.filter(i=>{
      if(!q) return true;
      return (i.artist && i.artist.toLowerCase().includes(q)) || (i.city && i.city.toLowerCase().includes(q));
    });
    for(const c of filtered){
      const node = tpl.content.cloneNode(true);
      node.querySelector('.thumb').src = c.image;
      node.querySelector('.thumb').alt = c.artist;
      node.querySelector('.artist').textContent = c.artist;
      node.querySelector('.city').textContent = '📍 ' + c.city;
      node.querySelector('.venue').textContent = '🏟 ' + c.venue;
      node.querySelector('.date').textContent = '🗓 ' + c.date;
      const details = node.querySelector('.details');
      details.href = '/artist/' + c.artistId + '?lang=' + lang;
      const buyBtn = node.querySelector('.buy');
      buyBtn.addEventListener('click', ()=> showModal(c.concertId, c.artist));
      list.appendChild(node);
    }
  }

  // open modal if ?open=concertId
  const params = new URLSearchParams(window.location.search);
  if(params.has('open')) {
    const id = parseInt(params.get('open'),10);
    // fetch concert to get artist name
    fetch('/api/concerts?lang='+lang).then(r=>r.json()).then(data=>{
      const c = data.find(x=>x.concertId===id);
      if(c) showModal(c.concertId, c.artist);
    });
  }

  await load();
})();
