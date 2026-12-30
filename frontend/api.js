const api = (() => {
  const base = "http://localhost:8080/api";
  const session = id => "/sessions/" + encodeURIComponent(id);

  async function request(path, options) {
    let response;
    try {
      response = await fetch(base + path, options);
    } catch {
      throw new Error("Backend tidak terjangkau. Periksa koneksi ke port 8080.");
    }
    if (response.status === 404 && path.startsWith("/sessions/")) {
      throw Object.assign(new Error("Sesi atau saran tidak ditemukan. Unggah ulang dokumen."), {expired:true});
    }
    if (response.status !== 200) {
      const body = await response.json().catch(() => ({}));
      throw new Error(body.error || "Permintaan gagal (HTTP " + response.status + ").");
    }
    return response;
  }

  async function review(file, onEvent) {
    const body = new FormData();
    body.append("file", file);
    const response = await request("/review", {method:"POST", body});
    const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
    let buffer = "";
    try {
      while (true) {
        const {value, done} = await reader.read();
        const lines = (buffer + (value || "")).split("\n");
        buffer = done ? "" : lines.pop();
        for (const line of lines) {
          if (!line.trim()) continue;
          const event = JSON.parse(line);
          if (event.type === "error") throw new Error(event.data?.message || event.data?.error || String(event.data));
          onEvent(event);
          if (event.type === "done") return;
        }
        if (done) throw new Error("Aliran review terputus. Unggah ulang dokumen.");
      }
    } finally {
      await reader.cancel().catch(() => {});
    }
  }

  async function decide(sessionId, id, action, edited_text) {
    const response = await request(session(sessionId) + "/suggestions/" + encodeURIComponent(id) + "/decision", {
      method:"POST", headers:{"Content-Type":"application/json"},
      body:JSON.stringify({action, edited_text, actor:"legal_officer"})
    });
    return response.json();
  }

  async function download(id, format) {
    const response = await request(session(id) + "/export" + (format === "docx" ? "/docx" : ""));
    if (format === "docx") return response.blob();
    const {markdown_memo} = await response.json();
    if (!markdown_memo) throw new Error("Memo kosong.");
    return new Blob([markdown_memo], {type:"text/markdown;charset=utf-8"});
  }

  return {review, decide, download};
})();
