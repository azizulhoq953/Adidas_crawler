((S) => {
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

  const section = (re, need) => {
    for (const h of deep('h1,h2,h3,h4,h5,p,span,div,button,summary')) {
      if (h.children.length > 3 || !re.test(clean(h)) || clean(h).length > 60) continue;
      let n = h;
      for (let i = 0; i < 5 && n; i++, n = n.parentElement) if (!need || n.querySelector(need)) return n;
    }
    return null;
  };

  // Helper to get content inside an accordion button's panel
  const accordionContent = (titleRe) => {
    const btns = [...document.querySelectorAll('[data-testid="accordion"] button, button[aria-expanded]')];
    for (const b of btns) {
      if (titleRe.test(clean(b))) {
        const panelId = b.getAttribute('aria-controls');
        if (panelId) {
          const panel = document.getElementById(panelId);
          if (panel) return panel;
        }
        if (b.parentElement && b.parentElement.nextElementSibling) {
          return b.parentElement.nextElementSibling;
        }
        if (b.nextElementSibling) {
          return b.nextElementSibling;
        }
      }
    }
    return null;
  };

  // 1. Breadcrumb & Category
  let bread = texts('breadcrumb');
  if (!bread.length && crumbs?.itemListElement) {
    bread = crumbs.itemListElement.map(x => x.name || x.item?.name).filter(Boolean);
  }
  if (!bread.length) {
    bread = uniq([...document.querySelectorAll('nav a, ol li a')].map(clean).filter(t => t && t.length < 40 && !/カート|ログイン|検索|ヘルプ|ホーム|戻る/.test(t)));
  }
  const purpose = clean(document.querySelector('[data-testid="product-purpose-summary"]'));
  const category = one('category') || purpose || prod.category || (bread.length > 1 ? bread[bread.length - 1] : (bread[0] || ''));

  // 2. Available Sizes
  let sizes = uniq(texts('sizes'));
  if (!sizes.length) {
    const buyRoot = document.querySelector('[data-testid="buy-section"]') || document;
    sizes = uniq([...buyRoot.querySelectorAll('button:not([disabled])')]
      .map(clean)
      .filter(t => /^(\d{2}(\.\d)?\s?cm|2XS|XS|S|M|L|XL|2XL|3XL|4XL|J\/[A-Z0-9]+|FREE|ONE SIZE)$/i.test(t)));
  }

  // 3. Size Sense / Fit feedback
  const sense = all('sizeSense')[0];
  let sizeSense = sense ? (sense.getAttribute('aria-label') || clean(sense) || (sense.className.match(/marker_(\d+(_\d+)?)/) || [,''])[1].replace('_', '.')) : '';
  if (!sizeSense) {
    const fitSec = section(/サイズ感|フィット感|小さめ.*大きめ/i);
    if (fitSec) {
      const meter = fitSec.querySelector('[aria-valuenow], [aria-label*="/"], [style*="left:"], [style*="width:"]');
      sizeSense = meter ? (meter.getAttribute('aria-valuenow') || meter.getAttribute('aria-label') || meter.getAttribute('style') || '') : clean(fitSec).slice(0, 80);
    }
  }

  // 4. Description & Specifications (from "説明" and "詳細" accordions)
  let descTitle = one('descTitle');
  let description = one('description') || prod.description || '';
  let bullets = texts('bullets');

  const descPanel = accordionContent(/^説明$|商品説明/);
  if (descPanel) {
    if (!descTitle) descTitle = clean(descPanel.querySelector('h2, h3, h4, strong'));
    if (!description) {
      const ps = [...descPanel.querySelectorAll('p')].map(clean).filter(t => t.length > 10);
      description = ps.length ? ps.join('\n') : clean(descPanel).replace(descTitle, '').trim();
    }
  }
  const specPanel = accordionContent(/^詳細$|仕様/);
  if (specPanel && !bullets.length) {
    bullets = uniq([...specPanel.querySelectorAll('li')].map(clean).filter(Boolean));
  }

  // 5. Size Chart Tables
  const grid = t => [...t.rows].map(r => [...r.cells].map(clean));
  const chart = section(/サイズ表|size (chart|guide)/i, 'table');
  let tables = (chart ? [...chart.querySelectorAll('table')] : deep('table')).filter(t =>
    /胸囲|バスト|ウエスト|ヒップ|背丈|着丈|身丈|足長|サイズ|chest|bust|waist|hip|length|2XS|XS|S|M|L|XL|22\.0|25\.0/i.test(t.innerText)
  ).map(grid).filter(g => g.length);
  if (!tables.length) tables = deep('table.sizeChartTable').map(grid).filter(g => g.length);
  if (tables.length === 2 && tables[0][0].length === 1 && tables[0].length === tables[1].length)
    tables = [tables[0].map((r, i) => r.concat(tables[1][i]))];

  // 6. Coordinated Products
  let co = all('coordinateItems');
  if (!co.length) {
    co = [...document.querySelectorAll('[data-testid="style-card"], [data-testid="styles-carousel"] a[href]')];
  }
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

  // 7. Reviews & Ratings
  const ratingBtn = clean(document.querySelector('[data-testid="rating-stars-button"]'));
  const ratingMatch = ratingBtn.match(/(\d+(?:\.\d+)?)\s*\((\d+)\)/);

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
  if (!reviews.length) {
    const revPanel = accordionContent(/商品レビュー＆評価|レビュー/);
    if (revPanel) {
      const cards = [...revPanel.querySelectorAll('article, [class*="review-card" i], [class*="ReviewCard" i]')];
      reviews = cards.map(c => {
        const txt = clean(c);
        const dateM = txt.match(/\d{4}[年\/\-]\d{1,2}[月\/\-]\d{1,2}日?/);
        const starM = txt.match(/([1-5](?:\.\d)?)\s*(?:\/\s*5|つ星)/);
        return {
          date: clean(c.querySelector('time')) || (dateM ? dateM[0] : ''),
          title: clean(c.querySelector('h3, h4, strong')),
          description: clean(c.querySelector('p')) || txt.slice(0, 200),
          rating: starM ? starM[1] : '',
          reviewerId: clean(c.querySelector('[class*="author" i], [class*="user" i], [class*="nickname" i]')),
          subRatings: ''
        };
      }).filter(r => r.description && r.description.length > 5);
    }
  }
  if (!reviews.length) reviews = [].concat(prod.review || []).map(r => ({
    date: r.datePublished || '', title: r.name || '', description: r.reviewBody || '',
    rating: String(r.reviewRating?.ratingValue ?? ''), reviewerId: r.author?.name || '', subRatings: ''
  }));

  // 8. Keywords / Tags
  const tagSec = section(/関連キーワード|タグ|キーワード/i, 'a[href]');
  const tagLinks = tagSec ? [...tagSec.querySelectorAll('a[href]')].map(clean) : [];
  const keywordEls = uniq(
    texts('keywords')
      .concat(tagLinks)
      .concat([...document.querySelectorAll('meta[name="keywords" i]')].map(e => e.content).join(',').split(','))
      .concat(bread)
      .concat(purpose ? [purpose] : [])
      .map(x => x.trim())
      .filter(t => t && t.length < 40)
  );
  const ldKeywords = [].concat(prod.keywords || []).map(String).join(',').split(',').map(x => x.trim()).filter(Boolean);

  const price = yen(one('price')) || (offer.price ? '¥' + offer.price : '');
  const original = yen(one('originalPrice'));

  return {
    url: location.href,
    number: code(location.pathname) || prod.sku || '',
    name: one('name') || prod.name || '',
    category,
    breadcrumb: bread,
    price, originalPrice: original, onSale: !!original && original !== price,
    imageUrls: uniq(all('images').map(img).concat([].concat(prod.image || []))),
    sizes,
    sizeSense,
    descTitle,
    description,
    bullets,
    functions: all('functions').map(f => {
      const n = clean(f.querySelector('h3,h4,h5,.item_title,strong'));
      return { name: n, description: clean(f).replace(n, '').trim() };
    }).filter(f => f.name),
    sizeTables: tables,
    coordinated,
    rating: one('rating') || (ratingMatch ? ratingMatch[1] : String(agg.ratingValue ?? '')),
    reviewCount: (one('reviewCount').match(/\d+/) || [ratingMatch ? ratingMatch[2] : String(agg.reviewCount ?? '')])[0],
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