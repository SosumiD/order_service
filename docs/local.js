async function start() {
  const official = await fetch('vendor/swagger-ui-bundle.js', {method: 'HEAD'});
  if (official.ok) {
    const css = document.createElement('link');
    css.rel = 'stylesheet';
    css.href = 'vendor/swagger-ui.css';
    document.head.append(css);
    const script = document.createElement('script');
    script.src = 'vendor/swagger-ui-bundle.js';
    script.onload = () => SwaggerUIBundle({url: 'openapi.json', dom_id: '#swagger-ui', validatorUrl: null});
    document.head.append(script);
    return;
  }
  const spec = await (await fetch('openapi.json')).json();
  const operations = document.querySelector('#operations');
  function add(parent, tag, text) {
    const node = document.createElement(tag);
    node.textContent = text || '';
    parent.append(node);
    return node;
  }
  add(operations, 'label', 'JWT access_token (для заказов)');
  const token = add(operations, 'input');
  for (const [path, methods] of Object.entries(spec.paths)) {
    for (const [method, operation] of Object.entries(methods)) {
      const panel = add(operations, 'details');
      add(panel, 'summary', `${method.toUpperCase()} ${path} — ${operation.summary}`);
      if (operation.description) add(panel, 'p', operation.description);
      const inputs = {};
      for (const name of [...path.matchAll(/\{([^}]+)\}/g)].map(match => match[1])) {
        add(panel, 'label', name);
        inputs[name] = add(panel, 'input');
        inputs[name].value = '1';
      }
      add(panel, 'label', 'X-Request-ID (необязательно)');
      const id = add(panel, 'input');
      let body;
      if (operation.requestBody) {
        add(panel, 'label', 'JSON');
        body = add(panel, 'textarea');
        body.rows = 5;
        body.value = JSON.stringify(path === '/api/v1/auth/token' ? {username:'writer',password:'writer_dev'} : method === 'post' ? {items:[{name:'Keyboard',quantity:1,price:500000}]} : {status:'processing'}, null, 2);
      }
      const button = add(panel, 'button', 'Execute');
      add(panel, 'p', 'Ответы: ' + Object.keys(operation.responses).join(', '));
      const output = add(panel, 'pre');
      button.onclick = async () => {
        const url = path.replace(/\{([^}]+)\}/g, (_, key) => encodeURIComponent(inputs[key].value));
        const headers = {};
        if (operation.security && token.value) headers.Authorization = 'Bearer ' + token.value;
        if (id.value) headers['X-Request-ID'] = id.value;
        if (body) headers['Content-Type'] = 'application/json';
        try {
          const response = await fetch(url, {method:method.toUpperCase(), headers, body:body?.value});
          const text = await response.text();
          if (path === '/api/v1/auth/token' && response.ok) token.value = JSON.parse(text).access_token;
          output.textContent = `${response.status} ${response.statusText}\nX-Request-ID: ${response.headers.get('X-Request-ID')}\n${text}`;
        } catch (error) { output.textContent = String(error); }
      };
    }
  }
}
start().catch(error => document.querySelector('#operations').textContent = String(error));
