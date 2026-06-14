class SchedulingPanel {
    constructor() {
        this.teams = [];
        this.priorities = [];
        this.resources = [];
        this.sites = [];
        this.ganttChart = null;
    }

    setSites(sites) {
        this.sites = sites;
    }

    async init() {
        try {
            [this.teams, this.priorities, this.resources] = await Promise.all([
                api.getRestorationTeams(),
                api.getSitePriorities(),
                api.getProtectionResources()
            ]);
            this.renderTeams();
            this.renderPriorities();
            this.renderResources();
        } catch (error) {
            console.error('加载调度数据失败:', error);
        }
    }

    renderTeams() {
        const container = document.getElementById('teams-list');
        if (!container) return;

        container.innerHTML = this.teams.map(t => `
            <div class="team-card">
                <div class="team-header">
                    <span class="team-name">${t.name}</span>
                    <span class="team-specialization">${t.specialization}</span>
                </div>
                <div class="team-info">
                    <div class="info-row">
                        <span>成员数量：</span>
                        <span>${t.member_count} 人</span>
                    </div>
                    <div class="info-row">
                        <span>技术等级：</span>
                        <div class="skill-bar">
                            <div class="skill-fill" style="width:${t.skill_level * 100}%;"></div>
                        </div>
                        <span class="skill-value">${(t.skill_level * 100).toFixed(0)}%</span>
                    </div>
                    <div class="info-row">
                        <span>日成本：</span>
                        <span>¥${t.cost_per_day.toLocaleString()}/天</span>
                    </div>
                </div>
                <div class="team-capabilities">
                    ${t.capabilities.map(c => `<span class="capability-tag">${c}</span>`).join('')}
                </div>
            </div>
        `).join('');
    }

    renderPriorities() {
        const container = document.getElementById('priorities-list');
        if (!container) return;

        const prioritySites = this.priorities.map(p => {
            const site = this.sites.find(s => s.id === p.site_id);
            return { ...p, site_name: site?.name || '未知石窟' };
        }).sort((a, b) => b.priority_score - a.priority_score);

        container.innerHTML = prioritySites.map((p, idx) => {
            const urgencyClass = p.urgency_level === '高' ? 'urgent' : 
                                p.urgency_level === '中' ? 'normal' : 'low';
            return `
                <div class="priority-item ${urgencyClass}">
                    <div class="priority-rank">${idx + 1}</div>
                    <div class="priority-info">
                        <div class="priority-site">${p.site_name}</div>
                        <div class="priority-level">紧急度：${p.urgency_level}</div>
                    </div>
                    <div class="priority-score">
                        <div class="score-circle">
                            ${(p.priority_score * 100).toFixed(0)}
                        </div>
                    </div>
                    <div class="priority-reason">${p.priority_reason}</div>
                </div>
            `;
        }).join('');
    }

    renderResources() {
        const container = document.getElementById('resources-list');
        if (!container) return;

        const resourceTypeMap = {
            'equipment': '设备',
            'material': '材料',
            'instrument': '仪器',
            'consumable': '耗材'
        };

        container.innerHTML = this.resources.map(r => {
            const statusClass = r.available_quantity >= r.total_quantity * 0.7 ? 'available' :
                              r.available_quantity >= r.total_quantity * 0.3 ? 'limited' : 'scarce';
            return `
                <div class="resource-item">
                    <div class="resource-header">
                        <span class="resource-name">${r.name}</span>
                        <span class="resource-type">${resourceTypeMap[r.resource_type] || r.resource_type}</span>
                    </div>
                    <div class="resource-info">
                        <div class="info-row">
                            <span>可用/总量：</span>
                            <span>${r.available_quantity}/${r.total_quantity} ${r.unit}</span>
                        </div>
                        <div class="info-row">
                            <span>存放位置：</span>
                            <span>${r.location}</span>
                        </div>
                        <div class="resource-bar">
                            <div class="resource-fill ${statusClass}" 
                                 style="width:${(r.available_quantity / r.total_quantity * 100)}%;"></div>
                        </div>
                    </div>
                </div>
            `;
        }).join('');
    }

    async optimizeScheduling() {
        const timeHorizon = parseInt(document.getElementById('time-horizon').value);
        const maxBudget = parseFloat(document.getElementById('max-budget').value) || 0;
        const prioritizeInput = document.getElementById('prioritize-sites').value;
        
        const prioritizeSites = prioritizeInput ? 
            prioritizeInput.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n)) : [];

        try {
            const result = await api.optimizeScheduling({
                time_horizon_days: timeHorizon,
                max_budget: maxBudget,
                prioritize_sites: prioritizeSites
            });
            this.renderSchedulingResult(result);
        } catch (error) {
            console.error('调度优化失败:', error);
            document.getElementById('scheduling-result').innerHTML = 
                `<p class="empty-hint">调度优化失败: ${error.message}</p>`;
        }
    }

    renderSchedulingResult(result) {
        const container = document.getElementById('scheduling-result');
        if (!container) return;

        const coverage = result.assignments.length / result.site_infos.length;
        const coverageClass = coverage >= 0.8 ? 'high' : coverage >= 0.5 ? 'medium' : 'low';

        container.innerHTML = `
            <div class="scheduling-summary">
                <h4>多石窟协同保护调度优化结果</h4>
                
                <div class="scheduling-stats">
                    <div class="stat-card large">
                        <div class="stat-label">目标函数值</div>
                        <div class="stat-value">${result.objective_value}</div>
                        <div class="stat-sub">综合优先级得分</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-label">总成本</div>
                        <div class="stat-value">¥${result.total_cost.toLocaleString()}</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-label">总工作天数</div>
                        <div class="stat-value">${result.total_work_days} 天</div>
                    </div>
                    <div class="stat-card">
                        <div class="stat-label">覆盖石窟</div>
                        <div class="stat-value risk-${coverageClass}">${result.assignments.length}/${result.site_infos.length}</div>
                    </div>
                </div>

                <div class="scheduling-recommendation">
                    <strong>优化建议：</strong>${result.recommendation}
                </div>

                <h5>石窟信息与优先级</h5>
                <div class="sites-table">
                    <table>
                        <thead>
                            <tr>
                                <th>石窟名称</th>
                                <th>风化速率</th>
                                <th>优先级</th>
                                <th>紧急度</th>
                                <th>预估工期</th>
                                <th>预估费用</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${result.site_infos.map(s => {
                                const assigned = result.assignments.some(a => a.site_id === s.site_id);
                                return `
                                <tr class="${assigned ? 'assigned' : 'unassigned'}">
                                    <td>${s.site_name} ${assigned ? '✓' : '○'}</td>
                                    <td>${s.weathering_rate}</td>
                                    <td>
                                        <div class="inline-bar">
                                            <div class="inline-fill" style="width:${s.priority_score * 100}%;"></div>
                                        </div>
                                        ${(s.priority_score * 100).toFixed(0)}
                                    </td>
                                    <td><span class="urgency-tag ${s.urgency_level}">${s.urgency_level}</span></td>
                                    <td>${s.required_work_days}天</td>
                                    <td>¥${s.estimated_cost.toLocaleString()}</td>
                                </tr>
                            `}).join('')}
                        </tbody>
                    </table>
                </div>

                <h5>调度任务分配</h5>
                <div class="assignments-table">
                    <table>
                        <thead>
                            <tr>
                                <th>修复团队</th>
                                <th>负责石窟</th>
                                <th>开始日期</th>
                                <th>结束日期</th>
                                <th>工期</th>
                                <th>费用</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${result.assignments.map(a => `
                                <tr>
                                    <td>${a.team_name}</td>
                                    <td>${a.site_name}</td>
                                    <td>第 ${a.start_day} 天</td>
                                    <td>第 ${a.end_day} 天</td>
                                    <td>${a.duration} 天</td>
                                    <td>¥${a.cost.toLocaleString()}</td>
                                </tr>
                            `).join('')}
                        </tbody>
                    </table>
                </div>

                <h5>甘特图</h5>
                <div class="gantt-container" style="height:400px;">
                    <canvas id="gantt-chart"></canvas>
                </div>

                <h5>资源使用率</h5>
                <div class="resource-usage">
                    ${Object.entries(result.resource_usage).map(([team, usage]) => `
                        <div class="usage-item">
                            <span class="usage-label">${team}</span>
                            <div class="usage-bar">
                                <div class="usage-fill" style="width:${usage}%;"></div>
                            </div>
                            <span class="usage-value">${usage.toFixed(1)}%</span>
                        </div>
                    `).join('')}
                </div>
            </div>
        `;

        this.renderGanttChart(result.gantt_data);
    }

    renderGanttChart(ganttData) {
        const ctx = document.getElementById('gantt-chart');
        if (!ctx || ganttData.length === 0) return;

        if (this.ganttChart) this.ganttChart.destroy();

        const teamNames = [...new Set(ganttData.map(t => t.team_name))];
        const maxEndDay = Math.max(...ganttData.map(t => t.end_day)) + 5;

        const teamColorMap = {};
        const colors = ['#3b82f6', '#8b5cf6', '#ec4899', '#f59e0b', '#10b981', '#06b6d4', '#ef4444'];
        teamNames.forEach((name, idx) => {
            teamColorMap[name] = colors[idx % colors.length];
        });

        const datasets = ganttData.map((task, idx) => ({
            label: task.task_name,
            data: [{
                x: [task.start_day, task.end_day],
                y: teamNames.indexOf(task.team_name)
            }],
            backgroundColor: teamColorMap[task.team_name],
            borderColor: teamColorMap[task.team_name],
            borderWidth: 1,
            barPercentage: 0.6,
            categoryPercentage: 0.8,
            taskPriority: task.priority
        }));

        this.ganttChart = new Chart(ctx, {
            type: 'bar',
            data: {
                labels: teamNames,
                datasets: datasets
            },
            options: {
                indexAxis: 'y',
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: { display: false },
                    title: {
                        display: true,
                        text: '保护修复任务甘特图',
                        color: '#f1f5f9'
                    },
                    tooltip: {
                        callbacks: {
                            label: function(context) {
                                const task = ganttData[context.dataIndex];
                                return [
                                    `${task.task_name}`,
                                    `团队: ${task.team_name}`,
                                    `时间: 第${task.start_day}天 - 第${task.end_day}天`,
                                    `优先级: ${(task.priority * 100).toFixed(0)}`,
                                    `工期: ${task.end_day - task.start_day + 1}天`
                                ];
                            }
                        }
                    }
                },
                scales: {
                    x: {
                        title: {
                            display: true,
                            text: '时间 (天)',
                            color: '#94a3b8'
                        },
                        min: 0,
                        max: maxEndDay,
                        ticks: { color: '#94a3b8' },
                        grid: { color: 'rgba(100,116,139,0.2)' }
                    },
                    y: {
                        ticks: { color: '#94a3b8' },
                        grid: { color: 'rgba(100,116,139,0.2)' }
                    }
                }
            }
        });
    }
}
