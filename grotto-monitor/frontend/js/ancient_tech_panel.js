class AncientTechPanel {
    constructor() {
        this.ancientTechs = [];
        this.modernTechs = [];
        this.mapMarkers = [];
        this.currentAncientTech = null;
        this.currentModernTech = null;
    }

    async init() {
        try {
            [this.ancientTechs, this.modernTechs, this.mapMarkers] = await Promise.all([
                api.getAncientTechs(),
                api.getModernTechs(),
                api.getTechMapMarkers()
            ]);
            this.renderTechLists();
            this.renderTechMap();
        } catch (error) {
            console.error('加载保护技术数据失败:', error);
        }
    }

    renderTechLists() {
        const ancientContainer = document.getElementById('ancient-tech-list');
        const modernContainer = document.getElementById('modern-tech-list');

        if (ancientContainer) {
            ancientContainer.innerHTML = this.ancientTechs.map(t => `
                <div class="tech-item ancient" data-id="${t.id}" 
                     onclick="ancientTechPanel.selectAncientTech(${t.id})">
                    <div class="tech-header">
                        <span class="tech-name">${t.name}</span>
                        <span class="tech-era">${t.dynasty}</span>
                    </div>
                    <div class="tech-category">${t.category}</div>
                    <div class="tech-description">${t.description.substring(0, 50)}...</div>
                </div>
            `).join('');
        }

        if (modernContainer) {
            modernContainer.innerHTML = this.modernTechs.map(t => `
                <div class="tech-item modern" data-id="${t.id}"
                     onclick="ancientTechPanel.selectModernTech(${t.id})">
                    <div class="tech-header">
                        <span class="tech-name">${t.name}</span>
                        <span class="tech-era">现代</span>
                    </div>
                    <div class="tech-category">${t.category}</div>
                    <div class="tech-description">${t.description.substring(0, 50)}...</div>
                </div>
            `).join('');
        }
    }

    selectAncientTech(techId) {
        this.currentAncientTech = this.ancientTechs.find(t => t.id === techId);
        
        document.querySelectorAll('#ancient-tech-list .tech-item').forEach(el => {
            el.classList.toggle('active', parseInt(el.dataset.id) === techId);
        });

        this.updateAncientTechDetail();
    }

    selectModernTech(techId) {
        this.currentModernTech = this.modernTechs.find(t => t.id === techId);
        
        document.querySelectorAll('#modern-tech-list .tech-item').forEach(el => {
            el.classList.toggle('active', parseInt(el.dataset.id) === techId);
        });

        this.updateModernTechDetail();
    }

    updateAncientTechDetail() {
        const detailEl = document.getElementById('ancient-tech-detail');
        if (!detailEl || !this.currentAncientTech) return;

        const t = this.currentAncientTech;
        const longevityScore = t.longevity_score || 0;
        const effectiveness = t.effectiveness_score || 0;
        const historicalValue = t.historical_value || 0;
        const overallScore = (longevityScore * 0.4 + effectiveness * 0.4 + historicalValue * 0.2) * 100;

        detailEl.innerHTML = `
            <h4>${t.name}</h4>
            <div class="tech-meta">
                <span class="meta-item"><strong>朝代：</strong>${t.dynasty}</span>
                <span class="meta-item"><strong>类别：</strong>${t.category}</span>
                <span class="meta-item"><strong>应用石窟：</strong>${t.applied_sites_count || 0}处</span>
            </div>
            <p class="tech-full-description">${t.description}</p>
            
            <h5>材料与工艺</h5>
            <p><strong>主要材料：</strong>${t.materials}</p>
            <p><strong>工艺流程：</strong>${t.technique_process}</p>
            
            <h5>长期效果评估</h5>
            <div class="score-grid">
                <div class="score-item">
                    <div class="score-label">耐久性</div>
                    <div class="score-bar">
                        <div class="score-fill" style="width:${longevityScore * 100}%;"></div>
                    </div>
                    <div class="score-value">${(longevityScore * 100).toFixed(0)}%</div>
                </div>
                <div class="score-item">
                    <div class="score-label">保护有效性</div>
                    <div class="score-bar">
                        <div class="score-fill" style="width:${effectiveness * 100}%;"></div>
                    </div>
                    <div class="score-value">${(effectiveness * 100).toFixed(0)}%</div>
                </div>
                <div class="score-item">
                    <div class="score-label">历史价值</div>
                    <div class="score-bar">
                        <div class="score-fill" style="width:${historicalValue * 100}%;"></div>
                    </div>
                    <div class="score-value">${(historicalValue * 100).toFixed(0)}%</div>
                </div>
                <div class="score-item overall">
                    <div class="score-label">综合评分</div>
                    <div class="score-bar overall">
                        <div class="score-fill" style="width:${overallScore}%;"></div>
                    </div>
                    <div class="score-value">${overallScore.toFixed(0)}</div>
                </div>
            </div>
            
            <h5>现存案例</h5>
            <p>${t.existing_examples}</p>
            
            <h5>现代参考价值</h5>
            <p>${t.modern_reference}</p>
        `;
    }

    updateModernTechDetail() {
        const detailEl = document.getElementById('modern-tech-detail');
        if (!detailEl || !this.currentModernTech) return;

        const t = this.currentModernTech;
        detailEl.innerHTML = `
            <h4>${t.name}</h4>
            <div class="tech-meta">
                <span class="meta-item"><strong>类别：</strong>${t.category}</span>
                <span class="meta-item"><strong>研发时间：</strong>${t.development_year}</span>
            </div>
            <p class="tech-full-description">${t.description}</p>
            
            <h5>技术参数</h5>
            <p><strong>主要材料：</strong>${t.materials}</p>
            <p><strong>使用寿命：</strong>${t.lifespan_years} 年</p>
            <p><strong>单位成本：</strong>${t.cost_per_sqm} 元/m²</p>
            <p><strong>施工周期：</strong>${t.application_time} 天/m²</p>
            
            <h5>效果指标</h5>
            <div class="score-grid">
                <div class="score-item">
                    <div class="score-label">保护效果</div>
                    <div class="score-bar">
                        <div class="score-fill" style="width:${t.effectiveness * 100}%;"></div>
                    </div>
                    <div class="score-value">${(t.effectiveness * 100).toFixed(0)}%</div>
                </div>
                <div class="score-item">
                    <div class="score-label">材料兼容性</div>
                    <div class="score-bar">
                        <div class="score-fill" style="width:${t.compatibility * 100}%;"></div>
                    </div>
                    <div class="score-value">${(t.compatibility * 100).toFixed(0)}%</div>
                </div>
                <div class="score-item">
                    <div class="score-label">可修复性</div>
                    <div class="score-bar">
                        <div class="score-fill" style="width:${t.reversibility * 100}%;"></div>
                    </div>
                    <div class="score-value">${(t.reversibility * 100).toFixed(0)}%</div>
                </div>
            </div>
            
            <h5>适用场景</h5>
            <p>${t.applicable_scenarios}</p>
        `;
    }

    renderTechMap() {
        const mapContainer = document.getElementById('tech-map');
        if (!mapContainer) return;

        mapContainer.innerHTML = `
            <div class="map-legend">
                <div class="legend-item"><span class="legend-dot ancient"></span>古代保护技术</div>
                <div class="legend-item"><span class="legend-dot modern"></span>现代保护技术</div>
            </div>
            <div class="map-canvas" id="map-canvas">
                ${this.mapMarkers.map(m => `
                    <div class="map-marker ${m.tech_type === 'ancient' ? 'ancient' : 'modern'}"
                         style="left:${m.map_x}%;top:${m.map_y}%;"
                         title="${m.site_name}: ${m.tech_names.join(', ')}"
                         onclick="ancientTechPanel.showMarkerInfo(${m.site_id})">
                        <div class="marker-icon">${m.tech_type === 'ancient' ? '古' : '今'}</div>
                        <div class="marker-tooltip">
                            <div class="tooltip-title">${m.site_name}</div>
                            <div class="tooltip-content">${m.tech_names.join('<br>')}</div>
                        </div>
                    </div>
                `).join('')}
            </div>
        `;
    }

    showMarkerInfo(siteId) {
        const marker = this.mapMarkers.find(m => m.site_id === siteId);
        if (!marker) return;

        alert(`${marker.site_name}\n\n保护技术：\n${marker.tech_names.join('\n')}`);
    }

    async compareTechniques() {
        const ancientId = parseInt(document.getElementById('compare-ancient').value);
        const modernId = parseInt(document.getElementById('compare-modern').value);

        if (!ancientId || !modernId) {
            alert('请选择要对比的古代技术和现代技术');
            return;
        }

        try {
            const result = await api.compareTechniques({
                ancient_tech_id: ancientId,
                modern_tech_id: modernId
            });
            this.renderComparisonResult(result);
        } catch (error) {
            console.error('技术对比失败:', error);
            document.getElementById('comparison-result').innerHTML = 
                `<p class="empty-hint">对比失败: ${error.message}</p>`;
        }
    }

    renderComparisonResult(result) {
        const container = document.getElementById('comparison-result');
        if (!container) return;

        const overallScore = result.overall_score;
        const recommendation = result.recommendation;
        const advantage = overallScore > 0.6 ? '现代技术综合优势明显' : 
                          overallScore < 0.4 ? '古代技术在特定方面仍有优势' : '两者各有优劣，可结合使用';

        container.innerHTML = `
            <div class="comparison-summary">
                <h4>古今保护技术对比分析</h4>
                <div class="comparison-header">
                    <div class="comparison-tech ancient">
                        <div class="tech-name">${result.ancient_tech.name}</div>
                        <div class="tech-era">${result.ancient_tech.dynasty}</div>
                    </div>
                    <div class="comparison-vs">VS</div>
                    <div class="comparison-tech modern">
                        <div class="tech-name">${result.modern_tech.name}</div>
                        <div class="tech-era">现代</div>
                    </div>
                </div>

                <div class="comparison-score">
                    <div class="score-label">综合相似度</div>
                    <div class="score-circle">
                        <svg width="120" height="120" viewBox="0 0 120 120">
                            <circle cx="60" cy="60" r="50" fill="none" stroke="#334155" stroke-width="8"/>
                            <circle cx="60" cy="60" r="50" fill="none" stroke="#3b82f6" stroke-width="8"
                                    stroke-dasharray="${overallScore * 314} 314"
                                    transform="rotate(-90 60 60)"
                                    stroke-linecap="round"/>
                            <text x="60" y="65" text-anchor="middle" fill="#f1f5f9" font-size="20" font-weight="bold">
                                ${(overallScore * 100).toFixed(0)}%
                            </text>
                        </svg>
                    </div>
                    <div class="score-description">${advantage}</div>
                </div>

                <h5>指标对比</h5>
                <div class="comparison-table">
                    <table>
                        <thead>
                            <tr>
                                <th>评估维度</th>
                                <th>${result.ancient_tech.name}</th>
                                <th>${result.modern_tech.name}</th>
                                <th>更优</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${result.dimension_scores.map(d => `
                                <tr>
                                    <td>${d.dimension}</td>
                                    <td>${(d.ancient_score * 100).toFixed(0)}%</td>
                                    <td>${(d.modern_score * 100).toFixed(0)}%</td>
                                    <td>${d.ancient_score > d.modern_score ? 
                                        '<span class="better-ancient">古代</span>' : 
                                        '<span class="better-modern">现代</span>'}</td>
                                </tr>
                            `).join('')}
                        </tbody>
                    </table>
                </div>

                <div class="comparison-advantages">
                    <div class="advantages-col">
                        <h5>古代技术优势</h5>
                        <ul>
                            ${result.ancient_advantages.map(a => `<li>${a}</li>`).join('')}
                        </ul>
                    </div>
                    <div class="advantages-col">
                        <h5>现代技术优势</h5>
                        <ul>
                            ${result.modern_advantages.map(a => `<li>${a}</li>`).join('')}
                        </ul>
                    </div>
                </div>

                <div class="comparison-recommendation">
                    <h5>综合建议</h5>
                    <p>${recommendation}</p>
                </div>
            </div>
        `;
    }
}
