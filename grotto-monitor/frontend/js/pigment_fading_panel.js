class PigmentFadingPanel {
    constructor() {
        this.pigments = [];
        this.currentPigment = null;
        this.spectrumChart = null;
        this.fadingChart = null;
        this.animationFrame = null;
        this.currentStep = 0;
    }

    async init() {
        try {
            this.pigments = await api.getPigments();
            this.renderPigmentList();
        } catch (error) {
            console.error('加载颜料数据失败:', error);
        }
    }

    renderPigmentList() {
        const container = document.getElementById('pigment-list');
        if (!container) return;

        container.innerHTML = this.pigments.map(p => `
            <div class="pigment-item" data-id="${p.id}" onclick="pigmentPanel.selectPigment(${p.id})">
                <div class="pigment-color" style="background-color: ${p.color_hex};"></div>
                <div class="pigment-info">
                    <div class="pigment-name">${p.name}</div>
                    <div class="pigment-chinese">${p.chinese_name}</div>
                </div>
            </div>
        `).join('');
    }

    async selectPigment(pigmentId) {
        this.currentPigment = this.pigments.find(p => p.id === pigmentId);
        
        document.querySelectorAll('.pigment-item').forEach(el => {
            el.classList.toggle('active', parseInt(el.dataset.id) === pigmentId);
        });

        try {
            const spectrum = await api.getPigmentSpectrum(pigmentId);
            this.renderSpectrumChart(spectrum);
            this.updatePigmentInfo();
        } catch (error) {
            console.error('加载光谱数据失败:', error);
        }
    }

    updatePigmentInfo() {
        const infoEl = document.getElementById('pigment-info');
        if (!infoEl || !this.currentPigment) return;

        const p = this.currentPigment;
        infoEl.innerHTML = `
            <h4>${p.name} (${p.chinese_name})</h4>
            <div class="pigment-info-grid">
                <div class="info-item">
                    <div class="label">化学成分</div>
                    <div class="value">${p.chemical_formula || '-'}</div>
                </div>
                <div class="info-item">
                    <div class="label">折射率</div>
                    <div class="value">${p.refractive_index || '-'}</div>
                </div>
                <div class="info-item">
                    <div class="label">粒径 (μm)</div>
                    <div class="value">${p.particle_size || '-'}</div>
                </div>
                <div class="info-item">
                    <div class="label">涂层厚度 (μm)</div>
                    <div class="value">${p.layer_thickness || '-'}</div>
                </div>
                <div class="info-item">
                    <div class="label">历史使用朝代</div>
                    <div class="value">${p.historical_period || '-'}</div>
                </div>
                <div class="info-item">
                    <div class="label">耐光性</div>
                    <div class="value">${p.light_fastness || '-'}</div>
                </div>
            </div>
            <p class="pigment-description">${p.description || ''}</p>
        `;
    }

    renderSpectrumChart(spectrum) {
        const ctx = document.getElementById('spectrum-chart');
        if (!ctx) return;
        
        if (this.spectrumChart) this.spectrumChart.destroy();

        const wavelengths = spectrum.map(s => s.wavelength);
        const kValues = spectrum.map(s => s.absorption_coeff);
        const sValues = spectrum.map(s => s.scattering_coeff);

        this.spectrumChart = new Chart(ctx, {
            type: 'line',
            data: {
                labels: wavelengths,
                datasets: [
                    {
                        label: '吸收系数 (K)',
                        data: kValues,
                        borderColor: '#ef4444',
                        backgroundColor: 'rgba(239,68,68,0.1)',
                        fill: true,
                        tension: 0.4,
                        yAxisID: 'y'
                    },
                    {
                        label: '散射系数 (S)',
                        data: sValues,
                        borderColor: '#3b82f6',
                        backgroundColor: 'rgba(59,130,246,0.1)',
                        fill: true,
                        tension: 0.4,
                        yAxisID: 'y1'
                    }
                ]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: { labels: { color: '#94a3b8' } },
                    title: { display: true, text: 'Kubelka-Munk 光谱数据', color: '#f1f5f9' }
                },
                scales: {
                    x: {
                        title: { display: true, text: '波长 (nm)', color: '#94a3b8' },
                        ticks: { color: '#94a3b8' },
                        grid: { color: 'rgba(100,116,139,0.2)' }
                    },
                    y: {
                        type: 'linear',
                        position: 'left',
                        title: { display: true, text: 'K (m⁻¹)', color: '#ef4444' },
                        ticks: { color: '#94a3b8' },
                        grid: { color: 'rgba(100,116,139,0.2)' }
                    },
                    y1: {
                        type: 'linear',
                        position: 'right',
                        title: { display: true, text: 'S (m⁻¹)', color: '#3b82f6' },
                        ticks: { color: '#94a3b8' },
                        grid: { drawOnChartArea: false }
                    }
                }
            }
        });
    }

    async simulateFading() {
        if (!this.currentPigment) {
            alert('请先选择一种颜料');
            return;
        }

        const lightIntensity = parseFloat(document.getElementById('fading-light').value);
        const temperature = parseFloat(document.getElementById('fading-temp').value);
        const humidity = parseFloat(document.getElementById('fading-humidity').value);
        const durationDays = parseInt(document.getElementById('fading-days').value);

        try {
            const result = await api.simulatePigmentFading({
                pigment_id: this.currentPigment.id,
                light_intensity: lightIntensity,
                temperature: temperature,
                humidity: humidity,
                duration_days: durationDays
            });

            this.renderFadingResult(result);
            this.startColorAnimation(result);
        } catch (error) {
            console.error('褪色模拟失败:', error);
            document.getElementById('fading-result').innerHTML = 
                `<p class="empty-hint">模拟失败: ${error.message}</p>`;
        }
    }

    renderFadingResult(result) {
        const container = document.getElementById('fading-result');
        if (!container) return;

        const finalDeltaE = result.color_series[result.color_series.length - 1].delta_e;
        const fadingLevel = finalDeltaE < 2 ? '轻微' : finalDeltaE < 5 ? '明显' : finalDeltaE < 10 ? '严重' : '非常严重';
        const fadeClass = finalDeltaE < 2 ? 'low' : finalDeltaE < 5 ? 'medium' : finalDeltaE < 10 ? 'high' : 'extreme';

        container.innerHTML = `
            <div class="fading-summary">
                <div class="fading-stats">
                    <div class="stat-card">
                        <div class="stat-label">最终色差 ΔE</div>
                        <div class="stat-value risk-${fadeClass}">${finalDeltaE.toFixed(2)}</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-label">褪色程度</div>
                        <div class="stat-value">${fadingLevel}</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-label">K/S 变化率</div>
                        <div class="stat-value">${((result.ks_ratio_change - 1) * 100).toFixed(1)}%</div>
                    </div>
                </div>
                <div class="color-preview-section">
                    <div class="color-preview">
                        <div class="preview-label">初始颜色</div>
                        <div class="preview-color" id="initial-color" 
                             style="background-color: ${result.color_series[0].hex_color};"></div>
                        <div class="preview-hex">${result.color_series[0].hex_color}</div>
                    </div>
                    <div class="color-arrow">→</div>
                    <div class="color-preview">
                        <div class="preview-label">${result.duration_days}天后</div>
                        <div class="preview-color" id="animated-color"
                             style="background-color: ${result.color_series[0].hex_color};"></div>
                        <div class="preview-hex" id="animated-hex">${result.color_series[0].hex_color}</div>
                    </div>
                    <div class="color-preview">
                        <div class="preview-label">最终颜色</div>
                        <div class="preview-color" 
                             style="background-color: ${result.color_series[result.color_series.length - 1].hex_color};"></div>
                        <div class="preview-hex">${result.color_series[result.color_series.length - 1].hex_color}</div>
                    </div>
                </div>
                <div class="fading-recommendation">
                    <strong>保护建议：</strong>${result.recommendation}
                </div>
            </div>
        `;

        this.renderFadingChart(result);
    }

    renderFadingChart(result) {
        const ctx = document.getElementById('fading-chart');
        if (!ctx) return;

        if (this.fadingChart) this.fadingChart.destroy();

        const labels = result.color_series.map(c => `${c.day}天`);
        const deltaEValues = result.color_series.map(c => c.delta_e);
        const reflectanceValues = result.reflectance_series.map(r => r.reflectance * 100);

        this.fadingChart = new Chart(ctx, {
            type: 'line',
            data: {
                labels,
                datasets: [
                    {
                        label: '色差 ΔE',
                        data: deltaEValues,
                        borderColor: '#f59e0b',
                        backgroundColor: 'rgba(245,158,11,0.1)',
                        fill: true,
                        tension: 0.4,
                        yAxisID: 'y'
                    },
                    {
                        label: '反射率 (%)',
                        data: reflectanceValues,
                        borderColor: '#10b981',
                        backgroundColor: 'rgba(16,185,129,0.1)',
                        fill: true,
                        tension: 0.4,
                        yAxisID: 'y1'
                    }
                ]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: { labels: { color: '#94a3b8' } },
                    title: { display: true, text: '颜料褪色过程', color: '#f1f5f9' }
                },
                scales: {
                    x: {
                        ticks: { color: '#94a3b8', maxTicksLimit: 10 },
                        grid: { color: 'rgba(100,116,139,0.2)' }
                    },
                    y: {
                        type: 'linear',
                        position: 'left',
                        title: { display: true, text: 'ΔE', color: '#f59e0b' },
                        ticks: { color: '#94a3b8' },
                        grid: { color: 'rgba(100,116,139,0.2)' }
                    },
                    y1: {
                        type: 'linear',
                        position: 'right',
                        title: { display: true, text: '反射率 (%)', color: '#10b981' },
                        ticks: { color: '#94a3b8' },
                        grid: { drawOnChartArea: false }
                    }
                }
            }
        });
    }

    startColorAnimation(result) {
        if (this.animationFrame) {
            cancelAnimationFrame(this.animationFrame);
        }

        this.currentStep = 0;
        const totalSteps = result.color_series.length;
        const colorEl = document.getElementById('animated-color');
        const hexEl = document.getElementById('animated-hex');
        if (!colorEl || !hexEl) return;

        const animate = () => {
            if (this.currentStep < totalSteps) {
                const colorData = result.color_series[this.currentStep];
                colorEl.style.backgroundColor = colorData.hex_color;
                hexEl.textContent = colorData.hex_color;
                this.currentStep++;
                this.animationFrame = setTimeout(() => {
                    requestAnimationFrame(animate);
                }, 100);
            }
        };

        animate();
    }

    stopAnimation() {
        if (this.animationFrame) {
            cancelAnimationFrame(this.animationFrame);
            clearTimeout(this.animationFrame);
            this.animationFrame = null;
        }
    }
}
