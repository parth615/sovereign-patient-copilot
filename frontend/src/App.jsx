import React, { useState } from 'react';

function App() {
  const [file, setFile] = useState(null);
  const [activeFilePath, setActiveFilePath] = useState('');
  const [status, setStatus] = useState('');
  const [vitals, setVitals] = useState('');
  const [suggestions, setSuggestions] = useState('');
  const [citations, setCitations] = useState('');
  const [isDone, setIsDone] = useState(false);
  const [emrStatus, setEmrStatus] = useState('');

  const handleFileChange = (e) => {
    setFile(e.target.files[0]);
    setIsDone(false);
    setEmrStatus('');
  };

  const handleUpload = async () => {
    if (!file) {
      alert("Please choose a patient file first.");
      return;
    }

    const formData = new FormData();
    formData.append("file", file);

    try {
      setStatus('Uploading record...');
      setVitals('');
      setSuggestions('');
      setCitations('');
      setIsDone(false);
      setEmrStatus('');

      const response = await fetch("http://localhost:8080/api/upload", {
        method: "POST",
        body: formData,
      });

      if (!response.ok) throw new Error("Upload failed");

      const data = await response.json();
      setActiveFilePath(data.file_path);
      
      setStatus('Connected. Awaiting analysis stream...');
      startSSEStream();
    } catch (err) {
      setStatus(`Error: ${err.message}`);
    }
  };

  const startSSEStream = () => {
    const eventSource = new EventSource("http://localhost:8080/api/stream");

    eventSource.addEventListener("system_update", (e) => {
      setStatus(e.data);
      if (e.data === "Done") {
        setIsDone(true);
        eventSource.close();
      }
    });

    eventSource.addEventListener("scribe_update", (e) => setVitals((prev) => prev + e.data + "\n"));
    eventSource.addEventListener("specialist_update", (e) => setSuggestions((prev) => prev + e.data + "\n"));
    eventSource.addEventListener("citations", (e) => setCitations((prev) => prev + e.data + "\n"));

    eventSource.onerror = () => eventSource.close();
  };

  const pushToEMR = async () => {
    setEmrStatus('Invoking MCP Tool...');
    try {
      const response = await fetch("http://localhost:8080/api/emr", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          file_path: activeFilePath,
          suggestions: suggestions
        }),
      });

      if (response.ok) {
        setEmrStatus('✅ Successfully synced with hospital EMR.');
      } else {
        setEmrStatus('❌ Failed to sync with EMR.');
      }
    } catch (err) {
      setEmrStatus('❌ Network error reaching EMR tool.');
    }
  };

  return (
    <div style={{ padding: '2rem', fontFamily: 'system-ui, sans-serif', maxWidth: '1200px', margin: '0 auto', backgroundColor: '#ffffff', minHeight: '100vh', color: '#1d1d1f' }}>
      <header style={{ marginBottom: '2rem', borderBottom: '1px solid #e5e5e7', paddingBottom: '1rem' }}>
        <h1 style={{ margin: 0, color: '#1d1d1f', fontSize: '2.5rem', fontWeight: '700' }}>Sovereign Patient-Journey Copilot 🩺</h1>
        <p style={{ color: '#86868b', marginTop: '0.5rem', fontSize: '1.1rem' }}>Local, private clinical data pipeline processing</p>
      </header>

      <section style={{ padding: '1.5rem', background: '#f5f5f7', borderRadius: '12px', marginBottom: '2rem', border: '1px solid #d2d2d7' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '1rem' }}>
          <input type="file" accept=".pdf" onChange={handleFileChange} style={{ color: '#1d1d1f' }} />
          <button onClick={handleUpload} style={{ padding: '0.75rem 1.5rem', background: '#0071e3', color: '#ffffff', border: 'none', borderRadius: '8px', cursor: 'pointer', fontWeight: '600', fontSize: '1rem' }}>
            Analyze Patient Record
          </button>
        </div>
        {status && <p style={{ marginTop: '1rem', fontWeight: '600', color: '#0071e3' }}>Status: {status}</p>}
      </section>

      <main style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '2rem' }}>
        <article style={{ border: '1px solid #d2d2d7', padding: '1.5rem', borderRadius: '12px', backgroundColor: '#f5f5f7' }}>
          <h2 style={{ marginTop: 0, color: '#1d1d1f', fontSize: '1.5rem', borderBottom: '1px solid #d2d2d7', paddingBottom: '0.5rem' }}>Agent A: Clinical Scribe</h2>
          <div style={{ background: '#ffffff', padding: '1rem', borderRadius: '8px', minHeight: '180px', whiteSpace: 'pre-wrap', color: '#1d1d1f', marginTop: '1rem', border: '1px solid #d2d2d7', boxShadow: 'inset 0 1px 2px rgba(0,0,0,0.05)' }}>
            {vitals || "Awaiting extraction execution..."}
          </div>
        </article>

        <article style={{ border: '1px solid #d2d2d7', padding: '1.5rem', borderRadius: '12px', backgroundColor: '#f5f5f7' }}>
          <h2 style={{ marginTop: 0, color: '#1d1d1f', fontSize: '1.5rem', borderBottom: '1px solid #d2d2d7', paddingBottom: '0.5rem' }}>Agent B: Medical Specialist</h2>
          <div style={{ background: '#ffffff', padding: '1rem', borderRadius: '8px', minHeight: '180px', whiteSpace: 'pre-wrap', color: '#1d1d1f', marginTop: '1rem', marginBottom: '1rem', border: '1px solid #d2d2d7', boxShadow: 'inset 0 1px 2px rgba(0,0,0,0.05)' }}>
            {suggestions || "Awaiting analysis orchestration..."}
          </div>
          
          {citations && (
            <div style={{ background: '#e8f4fd', padding: '1rem', borderRadius: '8px', fontSize: '0.95rem', color: '#004487', border: '1px solid #b3dbf2', fontWeight: '500', marginBottom: '1rem' }}>
              <strong>Verified Citations:</strong> {citations}
            </div>
          )}

          {isDone && (
            <div style={{ borderTop: '1px solid #d2d2d7', paddingTop: '1rem', marginTop: '1rem' }}>
              <button onClick={pushToEMR} style={{ width: '100%', padding: '0.75rem 1.5rem', background: '#34c759', color: '#ffffff', border: 'none', borderRadius: '8px', cursor: 'pointer', fontWeight: '600', fontSize: '1rem' }}>
                Approve & Push to EMR (MCP Tool)
              </button>
              {emrStatus && <p style={{ marginTop: '0.5rem', textAlign: 'center', fontWeight: '500', color: '#1d1d1f' }}>{emrStatus}</p>}
            </div>
          )}
        </article>
      </main>
    </div>
  );
}

export default App;