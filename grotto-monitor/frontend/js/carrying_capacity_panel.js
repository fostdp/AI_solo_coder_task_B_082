class CarryingCapacityPanel {
    constructor() {
        this.sites = [];
        this.currentSite = null;
        this.co2Chart = null;
        this.currentEnv = null;
    }

    setSites(sites) {
        this.sites = sites;
        this.renderSiteSelector();
    }

    setCurrentSite(site) {
        this.currentSite = site;
        if (site) {
            document.getElementById('capacity-site').value = site.id;
            this.loadCaveEnvironment();
        }
    }

    renderSiteSelector() {
        const select = document.getElementById('capacity-site');
        if (!select) return;
        
        select.innerHTML = '<option value="">选择石窟</option>' +
            this.sites.map(s => `<option value="${s.id}">${s.name}</option>`).join('');
    }

    async loadCaveEnvironment() {
        if (!this.currentSite) return;
        
        try {
            const env = await api.getCaveEnvironment(this.currentSite.id);
            this.currentEnv = env;
            this.renderEnvironmentInfo(env);
        } catch (error) {
            console.error('加载洞窟环境数据失败:', error);
        }
    }

    renderEnvironmentInfo(env) {
        const container = document.getElementById('env-info');
        if (!container) return;

        container.innerHTML = `
            <h4>${this.currentSite.name} - 洞窟微环境</h4>
            <div class="env-grid">
                <div class="env-item">
                    <div class="env-label">洞窟体积</div>
                    <div class="env-value">${env.cave_volume.toLocaleString()} m³</div>
                </div>
                <div class="env-item">
                    <div class="env-label">通风系数</div>
                    <div class="env-value">${env.ventilation_rate} h⁻¹</div>
                </div>
                <div class="env-item">
                    <div class="env-label">CO₂ 本底浓度</div>
                    <div class="env-value">${env.background_co2} ppm</div>
                </div>
                <div class="env-item">
                    <div class="env-label">开放时长</div>
                    <div class="env-value">${env.opening_hours} 小时/天</div>
                </div>
                <div class="env-item">
                    <div class="env-label">平均温度</div>
                    <div class="env-value">${env.avg_temperature}°C</div>
                </div>
                <div class="env-item">
                    <div class="env-label">平均湿度</div>
                    <div class="env-value">${env.avg_humidity}%</div>
                </div>
            </div>
            <div class="env-description">
                <p>${env.cave_description || ''}</p>
            </div>
        `;
    }

    async calculateCapacity() {
        const siteId = parseInt(document.getElementById('capacity-site').value);
        if (!siteId) {
            alert('请先选择石窟');
            return;
        }

        const visitDuration = parseFloat(document.getElementById('visit-duration').value);
        const co2Emission = parseFloat(document.getElementById('co2-emission').value);
        const co2Threshold = parseFloat(document.getElementById('co2-threshold').value);
        const groupSize = parseInt(document.getElementById('group-size').value);
        const intervalMinutes = parseInt(document.getElementById('interval-minutes').value);

        try {
            const result = await api.calculateCarryingCapacity(siteId, {
                visit_duration_minutes: visitDuration,
                visitor_co2_emission_lph: co2Emission,
                co2_threshold_ppm: co2Threshold,
                group_size: groupSize,
                group_interval_minutes: intervalMinutes
            });

            this.renderCapacityResult(result);
        } catch (error) {
            console.error('承载量计算失败:', error);
            document.getElementById('capacity-result').innerHTML = 
                `<p class="empty-hint">计算失败: ${error.message}</p>`;
        }
    }

    renderCapacityResult(result) {
        const container = document.getElementById('capacity-result');
        if (!container) return;

        const capacityLevel = result.max_instantaneous_capacity >= 50 ? 'high' : 
                             result.max_instantaneous_capacity >= 20 ? 'medium' : 'low';

        container.innerHTML = `
            <div class="capacity-summary">
                <h4>游客承载量评估结果</h4>
                <div class="capacity-stats">
                    <div class="stat-card large">
                        <div class="stat-label">最大瞬时承载量</div>
                        <div class="stat-value risk-${capacityLevel}">${result.max_instantaneous_capacity} 人</div>
                        <div class="stat-sub">同一时间洞窟内最大游客数</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-label">日最大承载量</div>
                        <div class="stat-value">${result.max_daily_capacity} 人/天</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-label">高峰 CO₂ 浓度</div>
                        <div class="stat-value">${result.peak_co2_ppm.toFixed(0)} ppm</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-label">恢复时间</div>
                        <div class="stat-value">${result.recovery_time_minutes} 分钟</div>
                    </div>
                </div>

                <div class="capacity-charts">
                    <div class="chart-container" style="height:300px;">
                        <canvas id="co2-chart"></canvas>
                    </div>
                </div>

                <div class="capacity-recommendations">
                    <h5>限流建议</h5>
                    <ul>
                        ${result.recommendations.map(r => `<li>${r}</li>`).join('')}
                    </ul>
                </div>

                ${result.current_co2_level ? `
                <div class="current-status">
                    <h5>当前实时状态</h5>
                    <div class="current-co2">
                        当前 CO₂: <span class="co2-value">${result.current_co2_level.toFixed(0)} ppm</span>
                        ${result.current_co2_level > result.co2_threshold ? 
                            '<span class="co2-warning">⚠️ 已超标</span>' : 
                            '<span class="co2-normal">✓ 正常</span>'}
                    </div>
                </div>
                ` : ''}
            </div>
        `;

        this.renderCO2Chart(result);
    }

    renderCO2Chart(result) {
        const ctx = document.getElementById('co2-chart');
        if (!ctx) return;

        if (this.co2Chart) this.co2Chart.destroy();

        const timeLabels = result.co2_time_series.map(p => 
            `${p.time_minutes < 60 ? p.time_minutes + '分钟' : 
              Math.floor(p.time_minutes/60) + '小时' + (p.time_minutes%60 || '') + '分'}`
        );
        const co2Values = result.co2_time_series.map(p => p.co2_ppm);

        const thresholdLine = new Array(co2Values.length).fill(result.co2_threshold);

        this.co2Chart = new Chart(ctx, {
            type: 'line',
            data: {
                labels: timeLabels,
                datasets: [
                    {
                        label: 'CO₂ 浓度 (ppm)',
                        data: co2Values,
                        borderColor: '#f59e0b',
                        backgroundColor: 'rgba(245,158,11,0.1)',
                        fill: true,
                        tension: 0.3,
                        pointRadius: 2,
                        pointHoverRadius: 5
                    },
                    {
                        label: 'CO₂ 阈值 (ppm)',
                        data: thresholdLine,
                        borderColor: '#ef4444',
                        borderDash: [5, 5],
                        pointRadius: 0,
                        fill: false
                    }
                ]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: { labels: { color: '#94a3b8' } },
                    title: { 
                        display: true, 
                        text: 'CO₂ 浓度随时间变化曲线', 
                        color: '#f1f5f9' 
                    },
                    tooltip: {
                        callbacks: {
                            label: function(context) {
                                let label = context.dataset.label || '';
                                if (label) label += ': ';
                                if (context.parsed.y !== null) {
                                    label += context.parsed.y.toFixed(1) + ' ppm';
                                }
                                return label;
                            }
                        }
                    }
                },
                scales: {
                    x: {
                        ticks: { 
                            color: '#94a3b8', 
                            maxTicksLimit: 12,
                            maxRotation: 45
                        },
                        grid: { color: 'rgba(100,116,139,0.2)' }
                    },
                    y: {
                        title: { 
                            display: true, 
                            text: 'CO₂ 浓度 (ppm)', 
                            color: '#94a3b8' 
                        },
                        ticks: { color: '#94a3b8' },
                        grid: { color: 'rgba(100,116,139,0.2)' }
                    }
                }
            }
        });
    }
}
