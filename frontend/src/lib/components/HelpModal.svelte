<script lang="ts">
  import { onMount, tick } from 'svelte'
  import { game } from '../game.svelte'

  let confirmingReset = $state(false)
  let modalElement = $state<HTMLElement | null>(null)
  let closeButton = $state<HTMLButtonElement | null>(null)

  const FOCUSABLE =
    'button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])'

  function close() {
    game.showHelp = false
    confirmingReset = false
  }

  function confirmReset() {
    void game.reset()
    close()
  }

  function focusables(): HTMLElement[] {
    if (!modalElement) return []
    return Array.from(modalElement.querySelectorAll<HTMLElement>(FOCUSABLE))
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      event.preventDefault()
      close()
      return
    }
    if (event.key !== 'Tab') return
    // focus trap: Tab วนอยู่ในหน้าต่างวิธีเล่นเท่านั้น
    const items = focusables()
    if (items.length === 0) {
      event.preventDefault()
      return
    }
    const first = items[0]
    const last = items[items.length - 1]
    const active = document.activeElement
    if (event.shiftKey) {
      if (active === first || !modalElement?.contains(active)) {
        event.preventDefault()
        last.focus()
      }
    } else if (active === last || !modalElement?.contains(active)) {
      event.preventDefault()
      first.focus()
    }
  }

  onMount(() => {
    const previous = document.activeElement
    window.addEventListener('keydown', onKeydown)
    void tick().then(() => closeButton?.focus())
    return () => {
      window.removeEventListener('keydown', onKeydown)
      if (previous instanceof HTMLElement && previous.isConnected) previous.focus()
    }
  })
</script>

<div
  class="modal-backdrop"
  role="presentation"
  onclick={(event) => event.target === event.currentTarget && close()}
>
  <div
    class="modal help-modal"
    role="dialog"
    aria-modal="true"
    aria-labelledby="help-title"
    bind:this={modalElement}
  >
    <div class="modal-head">
      <span class="modal-title" id="help-title">🌱 วิธีเล่นสวนครัวของฉัน</span>
      <button
        type="button"
        class="close-btn"
        aria-label="ปิดหน้าต่างวิธีเล่น"
        bind:this={closeButton}
        onclick={close}
      >
        ✕
      </button>
    </div>

    <div class="modal-body">
      <section>
        <h3>🎯 เป้าหมาย</h3>
        <p>
          คุณเป็นเจ้าของสวน 3D ที่เดินสำรวจได้ ปลูกผักสวนครัวอย่างผักบุ้ง กะเพรา และพริก
          แล้วนำผลผลิตไปขายที่แผงในตลาด เก็บเหรียญเพื่อขยายแปลง ซื้ออุปกรณ์
          และไต่เลเวลไปจนถึงเลเวลสูงสุด
        </p>
      </section>

      <section>
        <h3>🕹️ การควบคุม</h3>
        <div class="control-grid">
          <div class="control-row">
            <span class="keys"><kbd>W</kbd><kbd>A</kbd><kbd>S</kbd><kbd>D</kbd></span>
            <span>เดินหน้า/ซ้าย/ถอย/ขวา (ใช้ปุ่มลูกศรก็ได้)</span>
          </div>
          <div class="control-row">
            <span class="keys"><kbd>แป้นเว้นวรรค</kbd></span>
            <span>กระโดด (บนมือถือแตะปุ่มกระโดด)</span>
          </div>
          <div class="control-row">
            <span class="keys"><kbd>ลากเมาส์</kbd></span>
            <span>หมุนกล้องรอบตัวละคร</span>
          </div>
          <div class="control-row">
            <span class="keys"><kbd>ล้อเมาส์</kbd></span>
            <span>ซูมเข้า–ออก</span>
          </div>
          <div class="control-row">
            <span class="keys"><kbd>E</kbd></span>
            <span>โต้ตอบสิ่งที่อยู่ใกล้ตัว (แปลงผัก / แผงร้าน / สปริงเกอร์)</span>
          </div>
          <div class="control-row">
            <span class="keys"><kbd>Esc</kbd></span>
            <span>ปิดแผงร้านหรือยกเลิกโหมดวางสปริงเกอร์</span>
          </div>
          <div class="control-row">
            <span class="keys"><kbd>มือถือ</kbd></span>
            <span>ลากจอยสติ๊กซ้ายเพื่อเดิน • ลากครึ่งขวาของจอเพื่อหมุนกล้อง • แตะเพื่อโต้ตอบ</span>
          </div>
        </div>
        <p class="tip-line">
          ต้อง <strong>เดินเข้าไปใกล้</strong> แปลงหรือแผงร้านก่อน จึงจะโต้ตอบได้
          (มีวงไฮไลต์และป้ายบอกระยะช่วย)
        </p>
      </section>

      <section>
        <h3>🗺️ แผงร้าน 6 จุดในตลาด</h3>
        <ul class="station-list">
          <li><span>🛒</span><strong>ร้านเมล็ดพันธุ์</strong> — เลือกเมล็ดที่จะปลูก</li>
          <li><span>🚿</span><strong>ร้านอุปกรณ์</strong> — บัวรดน้ำ (ฟรี) และสปริงเกอร์</li>
          <li><span>⚖️</span><strong>แผงขายผลผลิต</strong> — ขายของจากโกดังตามราคาตลาด</li>
          <li><span>📋</span><strong>กระดานออเดอร์</strong> — ส่งของให้ลูกค้า รับโบนัสและค่าประสบการณ์</li>
          <li><span>🏆</span><strong>กระดานภารกิจ</strong> — รับรางวัลเมื่อทำครบ</li>
          <li><span>🛠️</span><strong>โต๊ะอัปเกรด</strong> — ขยายแปลงและอัปเกรดถาวร</li>
        </ul>
        <p class="tip-line">
          ตลาดอยู่ทางทิศใต้ของสวน (ด้านหลังตอนเริ่มเกม) — เดินผ่านประตูรั้วออกไป
          แล้วกด <kbd>E</kbd> หรือแตะที่แผง
        </p>
      </section>

      <section>
        <h3>🌱 เริ่มต้นครั้งแรก</h3>
        <ol class="step-list">
          <li>
            <strong>บัวรดน้ำมีติดตัวฟรีตั้งแต่เริ่ม</strong> —
            ไม่ต้องซื้อและรดน้ำได้ทันที
          </li>
          <li>ไปที่ร้านเมล็ดพันธุ์ เลือกเมล็ดที่ต้องการ (เริ่มเกมมี 120 💰)</li>
          <li>เดินกลับเข้าแปลง กด <kbd>E</kbd> หรือแตะแปลงว่างเพื่อปลูก</li>
          <li>เลือกเครื่องมือ 💧 รดน้ำให้ดินเปียก พืชจะโตเฉพาะตอนที่ยังมีน้ำ</li>
          <li>เมื่อพืชข้ามเฟส น้ำจะหมด — กลับมารดน้ำซ้ำอีกครั้ง</li>
          <li>พืชโตเต็มที่แล้ว เลือกเครื่องมือ 🧺 เก็บเกี่ยว</li>
          <li>นำผลผลิตไปขายที่แผงขายผลผลิต หรือเก็บไว้ส่งออเดอร์</li>
        </ol>
      </section>

      <section>
        <h3>🔄 วงจรการเติบโต</h3>
        <p>
          พืชมี 3 เฟส: <strong>🌰 เมล็ด → 🌱 ต้นกล้า → โตเต็มที่</strong>
          การเติบโตหยุดทันทีเมื่อดินแห้ง และจะรีเซ็ตเป็น “ยังไม่รดน้ำ”
          ทุกครั้งที่ข้ามเฟส จึงต้องรดน้ำใหม่ทุกช่วง
        </p>
        <p>
          ผลผลิตที่หนักกว่าจะดูใหญ่ขึ้นในแปลง น้ำหนักรวมต่อรอบจะแสดงเป็นกิโลกรัมเมื่อพร้อมเก็บ
          ร้านเมล็ดระบุว่าเก็บได้กี่รอบ พืชอย่างผักบุ้งและมะเขือเทศรดน้ำให้โตอีกรอบได้
          ส่วนแครอทกับกะหล่ำปลีจะคืนแปลงว่างหลังเก็บ
        </p>
      </section>

      <section>
        <h3>💰 การขายและออเดอร์</h3>
        <ul>
          <li>
            <strong>ตลาดมีชีวิต</strong> — ราคาพืชแต่ละชนิดขึ้นลงทุกวินาที (▲▼)
            ขายตอนราคาสูงจะได้กำไรมากขึ้น
          </li>
          <li>
            <strong>ขายมากเกินไป</strong> จะกดราคาพืชชนิดนั้นลงชั่วคราว
            แล้วค่อย ๆ ฟื้นกลับมา
          </li>
          <li>
            <strong>ออเดอร์ลูกค้า</strong> จ่ายโบนัสสูงกว่าตลาดและให้ค่าประสบการณ์
            แต่ต้องมีของในโกดังจริง — ปิด “ขายอัตโนมัติ” เพื่อเก็บของไว้ส่ง
          </li>
          <li>
            <strong>ภารกิจ</strong> มี 3 อย่างหมุนเวียน ทำครบแล้วกดรับเหรียญกับค่าประสบการณ์
          </li>
          <li>
            <strong>อัปเกรดถาวร</strong> — ปุ๋ยเร่งโต, ใบอนุญาตตลาด, ต่อรองเมล็ดพันธุ์
            และขยายแปลงได้ถึง 30 แปลง
          </li>
        </ul>
      </section>

      <section>
        <h3>💦 สปริงเกอร์</h3>
        <ul>
          <li>ซื้อได้ที่ร้านอุปกรณ์ในราคา <strong>320 💰</strong> (สูงสุด 6 ตัว)</li>
          <li>
            กด “วางในสวน” หรือปุ่ม 💦 บนแถบเครื่องมือ แล้วเลือกจุดบนพื้น —
            ต้องอยู่ในเขตรั้ว ไม่ทับแปลง และห่างกันอย่างน้อย 1.6 ม.
          </li>
          <li>
            สปริงเกอร์รดน้ำแปลงที่ยังโตไม่เต็มที่ในรัศมี <strong>4.2 ม.</strong>
            ให้อัตโนมัติทุกวินาที (รวมตอนออฟไลน์)
          </li>
          <li>เดินเข้าไปใกล้สปริงเกอร์แล้วกด <kbd>E</kbd> เพื่อเก็บคืนเข้าสต็อก</li>
        </ul>
      </section>

      <section>
        <h3>✨ เคล็ดลับ</h3>
        <ul>
          <li>
            พืชที่โตเต็มที่มีโอกาสกลายพันธุ์ <strong>🌟 ทองคำ</strong> (มูลค่า ×3)
            หรือ <strong>💪 ยักษ์</strong> (มูลค่า ×2 และผลผลิต ×2)
          </li>
          <li>ปลูกพืชหลายชนิดสลับกัน เพราะราคาแต่ละชนิดแกว่งไม่พร้อมกัน</li>
          <li>เปิด “ขายอัตโนมัติ” เมื่อต้องการเหรียญไว ๆ และปิดเมื่ออยากส่งออเดอร์</li>
          <li>ใช้ “รดน้ำทั้งสวน” บนแถบเครื่องมือได้เลย เพราะมีบัวรดน้ำติดตัวฟรี</li>
          <li>
            ถ้าเงินหมดและไม่มีพืชหรือผลผลิตเหลืออยู่ ให้กดปุ่ม <strong>🌱 ขอเมล็ดฟรี</strong>
            บนแถบเครื่องมือเพื่อเริ่มต้นใหม่
          </li>
        </ul>
      </section>

      <section>
        <h3>💾 การบันทึก</h3>
        <p>
          เซิร์ฟเวอร์บันทึกความคืบหน้าอัตโนมัติทุก ~8 วินาที และบันทึกทันทีเมื่อปิดระบบ
          กลับมาเปิดใหม่แล้วเล่นต่อได้ทันที — พืชที่รดน้ำไว้จะเติบโตต่อแม้ออฟไลน์
          สูงสุด 4 ชั่วโมง
        </p>
      </section>

      {#if confirmingReset}
        <div class="danger-box">
          <strong>⚠️ ยืนยันเริ่มสวนใหม่?</strong>
          <p>เหรียญ แปลง พืช อุปกรณ์ และความคืบหน้าทั้งหมดจะหายไป และไม่สามารถกู้คืนได้</p>
          <div class="danger-actions">
            <button type="button" class="btn btn-sm" onclick={() => (confirmingReset = false)}>
              ยกเลิก
            </button>
            <button type="button" class="btn btn-sm btn-danger" onclick={confirmReset}>
              ยืนยัน ล้างข้อมูลทั้งหมด
            </button>
          </div>
        </div>
      {:else}
        <div class="reset-row">
          <div>
            <strong>เริ่มใหม่</strong>
            <p>ล้างความคืบหน้าทั้งหมดและเริ่มสวนใหม่</p>
          </div>
          <button type="button" class="btn btn-sm btn-danger" onclick={() => (confirmingReset = true)}>
            รีเซ็ตเกม
          </button>
        </div>
      {/if}

      <p class="footnote">
        Backend: Go (standard library) · Frontend: Svelte 5 + TypeScript + Vite ·
        ฉาก 3D: three.js · บันทึกข้อมูลเป็นไฟล์ JSON
      </p>
    </div>

    <div class="modal-foot">
      <button type="button" class="btn btn-primary" onclick={close}>เริ่มทำสวนกันเลย! 🌱</button>
    </div>
  </div>
</div>

<style>
  .close-btn {
    display: grid;
    place-items: center;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.16);
    border: 1px solid rgba(255, 255, 255, 0.25);
    color: #f0fdf4;
    font-size: 0.8rem;
  }

  .close-btn:hover {
    background: rgba(255, 255, 255, 0.28);
  }

  /* จอสัมผัสต้องแตะง่าย — ปุ่มปิดอย่างน้อย 44×44 */
  @media (pointer: coarse) {
    .close-btn {
      width: 44px;
      height: 44px;
      font-size: 0.95rem;
    }
  }

  .help-modal section {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .help-modal h3 {
    font-size: 0.9rem;
    color: var(--green-800);
  }

  .help-modal ul,
  .help-modal ol {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding-left: 18px;
    list-style: revert;
    font-size: 0.82rem;
  }

  .help-modal li {
    line-height: 1.6;
  }

  .help-modal strong {
    color: var(--ink);
  }

  .control-grid {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .control-row {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    font-size: 0.8rem;
    line-height: 1.5;
  }

  .keys {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 3px;
    min-width: 96px;
    flex-shrink: 0;
  }

  kbd {
    display: inline-grid;
    place-items: center;
    min-width: 22px;
    height: 22px;
    padding: 0 5px;
    border-radius: 6px;
    background: #fff;
    border: 1.5px solid var(--line);
    border-bottom-width: 3px;
    color: var(--ink);
    font-family: inherit;
    font-size: 0.68rem;
    font-weight: 700;
    line-height: 1;
    white-space: nowrap;
  }

  .tip-line {
    font-size: 0.78rem;
    line-height: 1.6;
    color: var(--ink-soft);
    background: var(--surface-2);
    border-radius: 10px;
    padding: 6px 9px;
  }

  .station-list li {
    display: flex;
    align-items: baseline;
    gap: 6px;
  }

  .station-list span {
    flex-shrink: 0;
  }

  .step-list li strong {
    display: block;
  }

  .danger-box {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px 12px;
    border-radius: 12px;
    background: #fef2f2;
    border: 1.5px solid #fecaca;
    color: #991b1b;
  }

  .danger-box p {
    font-size: 0.76rem;
    line-height: 1.5;
  }

  .danger-actions {
    display: flex;
    justify-content: flex-end;
    gap: 6px;
    margin-top: 2px;
  }

  .reset-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 10px 12px;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1.5px dashed var(--line);
  }

  .reset-row strong {
    font-size: 0.8rem;
  }

  .reset-row p {
    font-size: 0.72rem;
    color: var(--muted);
  }

  .footnote {
    font-size: 0.68rem;
    color: var(--muted);
    text-align: center;
    padding-top: 4px;
    border-top: 1px dashed var(--line);
    line-height: 1.6;
  }

  @media (max-width: 520px) {
    .modal-body {
      padding: 12px;
    }
    .control-row {
      flex-direction: column;
      gap: 2px;
    }

    .keys {
      min-width: 0;
    }

    .reset-row {
      flex-direction: column;
      align-items: flex-start;
    }

    .reset-row .btn {
      width: 100%;
      min-height: 44px;
    }
  }
</style>
