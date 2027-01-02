const api = (() => {
  const base = "http://localhost:8080/api";
  const session = id => "/sessions/" + encodeURIComponent(id);
  const interrupted = "Koneksi terputus saat review berlangsung. Periksa koneksi, lalu jalankan review lagi.";

  function reviewError(detail) {
    if (/docx contains no readable text/i.test(detail)) {
      return new Error("Dokumen .docx tidak berisi teks yang bisa dibaca. Pilih dokumen lain.");
    }
    if (/invalid docx|document\.xml|zip:|corrupt/i.test(detail)) {
      return new Error("Berkas .docx rusak atau formatnya tidak valid. Simpan ulang sebagai .docx, lalu coba lagi.");
    }
    return new Error(detail || "Review gagal. Coba lagi.");
  }

  async function request(path, options) {
    let response;
    try {
      response = await fetch(base + path, options);
    } catch {
      throw new Error("Tidak dapat menghubungi server Thermis. Pastikan backend aktif di port 8080, lalu coba lagi.");
    }
    if (response.status === 404 && path.startsWith("/sessions/")) {
      throw Object.assign(new Error("Sesi atau saran tidak ditemukan. Unggah ulang dokumen."), {expired:true});
    }
    if (response.status !== 200) {
      if (response.status === 502 && path.endsWith("/ask")) {
        throw new Error("Model AI tidak dapat menjawab. Pastikan model aktif, lalu coba lagi.");
      }
      const body = await response.json().catch(() => ({}));
      if (path === "/review") throw reviewError(body.error || body.message);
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
        const {value, done} = await reader.read().catch(() => { throw new Error(interrupted); });
        const lines = (buffer + (value || "")).split("\n");
        buffer = done ? "" : lines.pop();
        for (const line of lines) {
          if (!line.trim()) continue;
          let event;
          try {
            event = JSON.parse(line);
          } catch {
            throw new Error(done ? interrupted : "Respons review tidak valid. Jalankan review lagi.");
          }
          if (event.type === "error") throw reviewError(event.data?.message || event.data?.error || event.data);
          onEvent(event);
          if (event.type === "done") return;
        }
        if (done) throw new Error(interrupted);
      }
    } finally {
      await reader.cancel().catch(() => {});
    }
  }

  async function decide(sessionId, id, action, edited_text) {
    const response = await request(session(sessionId) + "/suggestions/" + encodeURIComponent(id) + "/decision", {
      method:"POST", headers:{"Content-Type":"application/json"},
      body:JSON.stringify(action === "undo" ? {action} : {action, edited_text, actor:"legal_officer"})
    });
    return response.json();
  }

  async function ask(id, {clause_id, rule_id}, question) {
    const response = await request(session(id) + "/ask", {
      method:"POST", headers:{"Content-Type":"application/json"},
      body:JSON.stringify({clause_id, rule_id, question})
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

  return {review, decide, ask, download};
})();
