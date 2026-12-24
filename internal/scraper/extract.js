((S) => {
  // Query that also pierces shadow roots (used by review widgets).
  const deep = (sel, root = document) => {
    const out = [...root.querySelectorAll(sel)];
    for (const el of root.querySelectorAll('*')) if (el.shadowRoot) out.push(...deep(sel, el.shadowRoot));
    return out;
  };
  const clean = e => (e ? (e.innerText || e.textContent || e.getAttribute('content') || '') : '').replace(/\s+/g, ' ').trim();
  const all = (key, root) => { for (const s of S[key] || []) { const r = deep(s, root); if (r.length) return r; } return []; };
  const one = (key, root) => clean(all(key, root)[0]);
  const texts = key => all(key).map(clean).filter(Boolean);
  const uniq = a => [...new Set(a.filter(Boolean))];
  const img = e => e ? new URL(e.getAttribute('data-src') || e.currentSrc || e.getAttribute('src') || '', location.href).href : '';
  const code = u => ((u || '').match(/\/(?:products\/)?([A-Z0-9]{6})(?:\/|\.html|$|\?)/) || [])[1] || '';
  const yen = t => ((t || '').match(/[¥￥]\s?[\d,]+|[\d,]+\s?円/) || [t || ''])[0];

  const ld = [];
  for (const s of document.querySelectorAll('script[type="application/ld+json"]')) {
    try { ld.push(...[].concat(JSON.parse(s.textContent)).flatMap(x => x['@graph'] || x)); } catch {}
  }
  const prod = ld.find(x => x['@type'] === 'Product') || {};
  const crumbs = ld.find(x => x['@type'] === 'BreadcrumbList');
  const offer = [].concat(prod.offers || [])[0] || {};
  const agg = prod.aggregateRating || {};

  // Smallest container around a heading that also holds what we need.
  const section = (re, need) => {
    for (const h of deep('h1,h2,h3,h4,h5,p,span,div,button')) {
      if (h.children.length > 2 || !re.test(clean(h)) || clean(h).length > 60) continue;
      let n = h;
      for (let i = 0; i < 4 && n; i++, n = n.parentElement) if (n.querySelector(need)) return n;
    }
    return null;
  };

  const grid = t => [...t.rows].map(r => [...r.cells].map(clean));
  const chart = section(/サイズ表|size (chart|guide)/i, 'table');
  let tables = (chart ? [...chart.querySelectorAll('table')] : deep('table')).filter(t =>
    /胸囲|バスト|ウエスト|ヒップ|背丈|着丈|身丈|chest|bust|waist|hip|length/i.test(t.innerText)
  ).map(grid).filter(g => g.length);
  if (!tables.length) tables = deep('table.sizeChartTable').map(grid).filter(g => g.length);
  // Some layouts keep row labels in a separate one-column table: join them.
  if (tables.length === 2 && tables[0][0].length === 1 && tables[0].length === tables[1].length)
    tables = [tables[0].map((r, i) => r.concat(tables[1][i]))];

  let co = all('coordinateItems');
  if (!co.length) {
    const s = section(/コーディネート|complete the (look|coordination)/i, 'a[href] img');
    co = s ? [...s.querySelectorAll('a[href]')].filter(a => a.querySelector('img')) : [];
  }
  const coordinated = co.map(c => {
    const a = c.matches('a[href]') ? c : c.querySelector('a[href]');
    const i = c.querySelector('img');
    const url = a ? a.href : '';
    return {
      name: clean(c.querySelector('[class*="title" i],[class*="name" i]')) || (i && i.alt) || '',
      price: yen((clean(c).match(/[¥￥]\s?[\d,]+|[\d,]+\s?円/) || [''])[0]),
      number: code(url) || code(img(i)) || c.getAttribute('data-articleid') || '',
      imageUrl: img(i), url
    };
  }).filter(c => c.name || c.url || c.imageUrl);

  let reviews = all('reviews').map(r => {
    const rating = r.querySelector('img[alt*="/"]');
    const subEntries = [...r.querySelectorAll('.BVRRRatingEntry,[class*="RatingEntry" i]')].map(e => {
      const label = clean(e.querySelector('.BVRRLabel,[class*="Label" i],dt'));
      const number = clean(e.querySelector('.BVRRRatingNumber,[class*="RatingNumber" i],dd')) ||
        (e.querySelector('img[alt]')?.alt || '');
      return label ? label + (number ? ': ' + number : '') : clean(e);
    }).filter(Boolean);
    return {
      date: one('reviewDate', r), title: one('reviewTitle', r), description: one('reviewText', r),
      rating: one('reviewRating', r) || (rating ? rating.alt : ''),
      reviewerId: one('reviewer', r),
      subRatings: subEntries.join(' | ')
    };
  });
  if (!reviews.length) reviews = [].concat(prod.review || []).map(r => ({
    date: r.datePublished || '', title: r.name || '', description: r.reviewBody || '',
    rating: String(r.reviewRating?.ratingValue ?? ''), reviewerId: r.author?.name || '', subRatings: ''
  }));

  const sense = all('sizeSense')[0];
  const price = yen(one('price')) || (offer.price ? '¥' + offer.price : '');
  const original = yen(one('originalPrice'));
  const bread = texts('breadcrumb');
  const category = one('category') || prod.category ||
    (bread.length ? bread[bread.length - 1] : '');
  const keywordEls = uniq(texts('keywords').concat(
    [...document.querySelectorAll('meta[name="keywords" i]')].map(e => e.content).join(',').split(',')
  ).map(x => x.trim()).filter(Boolean));
  const ldKeywords = [].concat(prod.keywords || []).map(String).join(',').split(',').map(x => x.trim()).filter(Boolean);

  return {
    url: location.href,
    number: code(location.pathname) || prod.sku || '',
    name: one('name') || prod.name || '',
    category,
    breadcrumb: bread.length ? bread : (crumbs?.itemListElement || []).map(x => x.name || x.item?.name),
    price, originalPrice: original, onSale: !!original && original !== price,
    imageUrls: uniq(all('images').map(img).concat([].concat(prod.image || []))),
    sizes: uniq(texts('sizes')),
    // The fit slider often encodes its position only in a class name.
    sizeSense: sense ? (sense.getAttribute('aria-label') || clean(sense) || (sense.className.match(/marker_(\d+(_\d+)?)/) || [,''])[1].replace('_', '.')) : '',
    descTitle: one('descTitle'),
    description: one('description') || prod.description || '',
    bullets: texts('bullets'),
    functions: all('functions').map(f => {
      const n = clean(f.querySelector('h3,h4,h5,.item_title,strong'));
      return { name: n, description: clean(f).replace(n, '').trim() };
    }).filter(f => f.name),
    sizeTables: tables,
    coordinated,
    rating: one('rating') || String(agg.ratingValue ?? ''),
    reviewCount: (one('reviewCount').match(/\d+/) || [String(agg.reviewCount ?? '')])[0],
    recommendRate: (one('recommendRate').match(/\d+\s?%?/) || [''])[0],
    subRatings: all('subRatings').filter(e => !e.closest('.BVRRContentReview')).map(e => ({
      label: clean(e.querySelector('.BVRRLabel,[class*="Label" i],dt')) || clean(e),
      score: e.querySelector('img[alt]')?.alt ||
        clean(e.querySelector('.BVRRRatingNumber,[class*="RatingNumber" i],dd'))
    })),
    reviews,
    keywords: uniq(keywordEls.concat(ldKeywords))
  };
})
