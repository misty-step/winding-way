package reference

// CSS extends the shared Winding Way shell for source notes and the US map.
const CSS = `
.ref{max-width:830px;margin:auto;overflow-wrap:anywhere}
.ref-index{max-width:1080px}
.ref h1{font-size:clamp(1.85rem,3.8vw,2.75rem)}
.ref h2{font-size:clamp(1.35rem,2.4vw,1.75rem);margin:1.7rem 0 .7rem}
.ref section{scroll-margin-top:1rem}
.ref .ref-intro{font:400 1.12rem/1.55 var(--sans);color:var(--dim);margin:1rem 0;max-width:65ch}
.ref .ref-note{color:var(--dim);font-size:.92rem;margin:.55rem 0}
.ref a,.ref summary{color:var(--accent);min-height:44px;max-width:100%;display:inline-flex;align-items:center;justify-content:flex-start;text-align:left;white-space:normal}
.ref summary{cursor:pointer;font-size:.93rem;font-weight:600}
.ref summary::-webkit-details-marker{display:none}
.ref summary::before{content:"+";font-size:1.1em;margin-right:.35rem}
.ref details[open] summary::before{content:"−"}
.ref summary:hover{text-decoration:underline}
.ref .ref-back{margin:0 0 .6rem}
.ref .ref-jump{display:none}
.ref .ref-map{display:grid;grid-template-columns:minmax(0,1.65fr) minmax(0,1fr);gap:2rem;align-items:center;margin:2rem 0}
.ref .ref-grid{display:grid;grid-template-columns:repeat(11,1fr);gap:5px}
.ref .ref-grid a{justify-content:center;aspect-ratio:1;min-width:44px;border-radius:4px;text-decoration:none;font-weight:650}
.ref .ref-grid a:hover{text-decoration:underline}
.ref .ref-map h2{margin-top:0;font-size:1.5rem}
.ref .ref-key{display:grid;grid-template-columns:auto 1fr;align-items:baseline;gap:.7rem;font-size:.93rem;margin:.85rem 0}
.ref .ref-badge{display:inline-block;min-width:85px;text-align:center;font:500 .76rem/1.5 var(--mono);border-radius:4px;padding:.2rem .42rem;white-space:nowrap}
.ref .ref-no_notice{background:#e6f4f0;color:#0a5446}
.ref .ref-low{background:#c8e7df;color:#0d3b33}
.ref .ref-moderate{background:#2c5d78;color:#fff}
.ref .ref-high{background:#102638;color:#fff;border:1px solid #3c5c70}
.ref-table{border-collapse:collapse;width:100%;font-size:.92rem;text-align:left;font-variant-numeric:tabular-nums}
.ref-table th,.ref-table td{padding:.37rem .55rem;border-bottom:1px solid var(--line)}
.ref-table td:nth-child(4){white-space:nowrap}
.ref-table td>span:not(.ref-badge){display:none}
.ref-rows{margin:1rem 0}
.ref-rows>div{display:grid;grid-template-columns:minmax(150px,25%) 1fr;gap:1.5rem;border-top:1px solid var(--line);padding:1rem 0}
.ref-rows dt{font-weight:650}
.ref-rows dt span{display:block;font-weight:450;font-size:.87rem;color:var(--dim)}
.ref-rows dd{margin:0;min-width:0}
.ref-rows details{margin-top:.25rem}
.ref-proof{padding:.85rem 1rem;background:var(--wash);border:1px solid var(--line);border-radius:8px;font-size:.96rem}
.ref-proof+.ref-proof{margin-top:.65rem}
.ref-proof blockquote{font:400 1rem/1.55 var(--sans);margin:.75rem 0 0}
.ref-proof blockquote::before{content:"“"}
.ref-proof blockquote::after{content:"”"}
.ref-proof .ref-note{font-size:.83rem;margin:0}
.ref-links{padding:0;list-style:none;margin:1rem 0}
.ref-links li{border-top:1px solid var(--line);padding:.45rem 0}
.ref-links li p{margin:.35rem 0}
.ref-links a{display:flex;justify-content:space-between;text-decoration:none;font-size:1.08rem}
.ref-links a:hover{text-decoration:underline}
.ref-links span{font-weight:400;color:var(--dim);font-size:.95rem}
.ref-paths{display:flex;gap:0 1.1rem;flex-wrap:wrap}
@media(max-width:1020px){
.ref .ref-map{grid-template-columns:1fr;gap:1.4rem}
.ref .ref-grid{max-width:620px}
}
@media(max-width:880px){
.ref-table thead{display:none}
.ref-table,.ref-table tbody{display:block}
.ref-table tr{display:grid;grid-template-columns:1fr auto;align-items:center;border-top:1px solid var(--line);gap:.2rem 1rem;padding:.5rem 0 1rem}
.ref-table td,.ref-table th{border:0;padding:0}
.ref-table td:nth-child(n+3){grid-column:1/-1}
.ref-table td>span:not(.ref-badge){display:inline;color:var(--dim);margin-right:.25rem}
.ref-table th a{font-size:1.1rem}
}
@media(max-width:640px){
.ref .ref-map{display:none}
.ref .ref-jump{display:block}
.ref .ref-jump nav{display:grid;grid-template-columns:repeat(auto-fit,minmax(44px,1fr));gap:5px;padding:.5rem 0}
.ref .ref-jump a{background:var(--tint);border-radius:4px;justify-content:center;text-decoration:none}
.ref-table{margin-top:1rem}
.ref-rows>div{grid-template-columns:1fr;gap:.5rem}
.ref-rows dt span{margin-top:.15rem}
.ref .ref-intro{font-size:1.05rem}
}
@media print{.ref .ref-grid,.ref .ref-back{display:none}.ref-proof a::after{content:attr(href);font-weight:400;margin-left:1em}}
`
