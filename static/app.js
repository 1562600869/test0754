let customers = [];
let pets = [];
let appointments = [];
let services = [];

const servicePrices = {
    '洗澡': 5000,
    '美毛': 8000,
    '修爪': 3000,
    '全套': 15000
};

document.addEventListener('DOMContentLoaded', () => {
    initTabs();
    setTodayDate();
    loadAllData();
});

function initTabs() {
    const tabBtns = document.querySelectorAll('.tab-btn');
    tabBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            const tabId = btn.dataset.tab;
            switchTab(tabId);
        });
    });
}

function switchTab(tabId) {
    document.querySelectorAll('.tab-btn').forEach(btn => btn.classList.remove('active'));
    document.querySelectorAll('.tab-content').forEach(content => content.classList.remove('active'));
    
    document.querySelector(`[data-tab="${tabId}"]`).classList.add('active');
    document.getElementById(tabId).classList.add('active');

    if (tabId === 'today') loadTodayAppointments();
    else if (tabId === 'appointments') loadAppointments();
    else if (tabId === 'customers') loadCustomers();
    else if (tabId === 'services') loadServices();
    else if (tabId === 'history') loadHistoryCustomers();
}

function setTodayDate() {
    const today = new Date();
    document.getElementById('today-date').textContent = today.toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
        weekday: 'long'
    });
}

async function loadAllData() {
    await Promise.all([
        loadCustomers(),
        loadPets(),
        loadTodayAppointments()
    ]);
}

async function apiCall(url, method = 'GET', data = null) {
    const options = { method, headers: { 'Content-Type': 'application/json' } };
    if (data) options.body = JSON.stringify(data);
    const response = await fetch(url, options);
    return response.json();
}

async function loadCustomers() {
    customers = await apiCall('/api/customers');
    renderCustomers();
    updateCustomerSelects();
    return customers;
}

async function loadPets() {
    pets = await apiCall('/api/pets');
    updatePetSelects();
    return pets;
}

async function loadTodayAppointments() {
    const list = await apiCall('/api/appointments/today');
    renderTodayList(list);
    return list;
}

async function loadAppointments() {
    appointments = await apiCall('/api/appointments');
    renderAppointments();
    return appointments;
}

async function loadServices() {
    services = await apiCall('/api/services');
    renderServices();
    return services;
}

async function loadHistoryCustomers() {
    const select = document.getElementById('history-customer-select');
    select.innerHTML = '<option value="">选择客户</option>';
    customers.forEach(c => {
        select.innerHTML += `<option value="${c.id}">${c.name} - ${c.phone}</option>`;
    });
}

async function loadCustomerHistory() {
    const customerId = document.getElementById('history-customer-select').value;
    if (!customerId) {
        document.getElementById('history-summary').innerHTML = '';
        document.getElementById('history-list').innerHTML = '';
        return;
    }

    const history = await apiCall(`/api/customers/${customerId}/history`);
    renderHistory(history);
}

function renderCustomers() {
    const container = document.getElementById('customers-list');
    if (!Array.isArray(customers)) {
        container.innerHTML = '<div class="empty-state">暂无客户数据</div>';
        return;
    }
    container.innerHTML = customers.map(c => {
        const customerPets = Array.isArray(pets) ? pets.filter(p => p.customer_id === c.id) : [];
        return `
            <div class="card">
                <div class="card-header">
                    <span class="card-title">${c.name}</span>
                    <span class="card-subtitle">${c.phone}</span>
                </div>
                <div class="card-body">
                    <p><strong>宠物：</strong>${customerPets.map(p => `${p.name}(${p.type})`).join('、') || '暂无'}</p>
                    ${customerPets.map(p => `
                        <p class="pet-info">• ${p.name} - ${p.type}${p.breed ? ' - ' + p.breed : ''}</p>
                    `).join('')}
                </div>
                <div class="card-actions">
                    <button class="btn-sm" onclick="editCustomer(${c.id})">编辑</button>
                    <button class="btn-sm btn-danger" onclick="deleteCustomer(${c.id})">删除</button>
                </div>
            </div>
        `;
    }).join('');
}

function renderTodayList(list) {
    const container = document.getElementById('today-list');
    if (!Array.isArray(list) || list.length === 0) {
        container.innerHTML = '<div class="empty-state">今天没有预约</div>';
        return;
    }
    container.innerHTML = list.map(a => `
        <div class="card ${a.status === 'completed' ? 'card-completed' : ''}">
            <div class="card-header">
                <span class="card-title">${a.pet_name}</span>
                <span class="badge ${a.status}">${a.status === 'completed' ? '已完成' : '待服务'}</span>
            </div>
            <div class="card-body">
                <p><strong>主人：</strong>${a.customer_name}</p>
                <p><strong>服务：</strong>${a.service_type}</p>
                <p><strong>时间：</strong>${formatTime(a.appointment_time)}</p>
                <p><strong>价格：</strong>${formatPrice(a.price)}</p>
            </div>
            <div class="card-actions">
                ${a.status !== 'completed' ? `
                    <button class="btn-sm btn-success" onclick="openServiceModal(${a.id}, ${a.pet_id}, '${a.service_type}', ${a.price})">完成服务</button>
                ` : ''}
            </div>
        </div>
    `).join('');
}

function renderAppointments() {
    const container = document.getElementById('appointments-list');
    if (!Array.isArray(appointments)) {
        container.innerHTML = '<div class="empty-state">暂无预约数据</div>';
        return;
    }
    container.innerHTML = appointments.map(a => `
        <div class="card ${a.status === 'completed' ? 'card-completed' : ''}">
            <div class="card-header">
                <span class="card-title">${a.pet_name}</span>
                <span class="badge ${a.status}">${a.status === 'completed' ? '已完成' : '待服务'}</span>
            </div>
            <div class="card-body">
                <p><strong>主人：</strong>${a.customer_name}</p>
                <p><strong>服务：</strong>${a.service_type}</p>
                <p><strong>时间：</strong>${formatTime(a.appointment_time)}</p>
                <p><strong>价格：</strong>${formatPrice(a.price)}</p>
            </div>
            <div class="card-actions">
                ${a.status !== 'completed' ? `
                    <button class="btn-sm" onclick="editAppointment(${a.id})">编辑</button>
                    <button class="btn-sm btn-success" onclick="openServiceModal(${a.id}, ${a.pet_id}, '${a.service_type}', ${a.price})">完成服务</button>
                    <button class="btn-sm btn-danger" onclick="deleteAppointment(${a.id})">删除</button>
                ` : ''}
            </div>
        </div>
    `).join('');
}

function renderServices() {
    const container = document.getElementById('services-list');
    if (!Array.isArray(services)) {
        container.innerHTML = '<div class="empty-state">暂无服务记录</div>';
        return;
    }
    container.innerHTML = services.map(s => `
        <div class="card">
            <div class="card-header">
                <span class="card-title">${s.pet_name}</span>
                <span class="badge completed">已完成</span>
            </div>
            <div class="card-body">
                <p><strong>主人：</strong>${s.customer_name}</p>
                <p><strong>服务：</strong>${s.service_type}</p>
                <p><strong>价格：</strong>${formatPrice(s.price)}</p>
                <p><strong>完成时间：</strong>${formatTime(s.completed_time)}</p>
                ${s.employee_note ? `<p><strong>备注：</strong>${s.employee_note}</p>` : ''}
            </div>
        </div>
    `).join('');
}

function renderHistory(history) {
    const summary = document.getElementById('history-summary');
    const list = document.getElementById('history-list');

    if (!history || !Array.isArray(history.records)) {
        summary.innerHTML = '';
        list.innerHTML = '';
        return;
    }

    summary.innerHTML = `
        <div class="summary-item">
            <span class="summary-label">累计消费</span>
            <span class="summary-value">${formatPrice(history.total_spent)}</span>
        </div>
        <div class="summary-item">
            <span class="summary-label">服务次数</span>
            <span class="summary-value">${history.records.length} 次</span>
        </div>
    `;

    list.innerHTML = history.records.map(r => `
        <div class="card">
            <div class="card-header">
                <span class="card-title">${r.pet_name}</span>
                <span class="badge completed">${r.service_type}</span>
            </div>
            <div class="card-body">
                <p><strong>价格：</strong>${formatPrice(r.price)}</p>
                <p><strong>完成时间：</strong>${formatTime(r.completed_time)}</p>
                ${r.employee_note ? `<p><strong>备注：</strong>${r.employee_note}</p>` : ''}
            </div>
        </div>
    `).join('');
}

function updateCustomerSelects() {
    const selects = ['pet-customer'];
    selects.forEach(id => {
        const select = document.getElementById(id);
        if (select && Array.isArray(customers)) {
            const currentValue = select.value;
            select.innerHTML = '<option value="">选择客户</option>';
            customers.forEach(c => {
                select.innerHTML += `<option value="${c.id}">${c.name} - ${c.phone}</option>`;
            });
            select.value = currentValue;
        }
    });
}

function updatePetSelects() {
    const select = document.getElementById('appointment-pet');
    if (select && Array.isArray(pets)) {
        const currentValue = select.value;
        select.innerHTML = '<option value="">选择宠物</option>';
        pets.forEach(p => {
            const owner = customers.find(c => c.id === p.customer_id);
            const ownerName = owner ? owner.name : '未知';
            select.innerHTML += `<option value="${p.id}">${p.name} (${ownerName} - ${p.type})</option>`;
        });
        select.value = currentValue;
    }
}

function openCustomerModal() {
    document.getElementById('customer-modal-title').textContent = '新增客户';
    document.getElementById('customer-form').reset();
    document.getElementById('customer-id').value = '';
    document.getElementById('customer-modal').style.display = 'flex';
}

function openPetModal() {
    document.getElementById('pet-modal-title').textContent = '新增宠物';
    document.getElementById('pet-form').reset();
    document.getElementById('pet-id').value = '';
    updateCustomerSelects();
    document.getElementById('pet-modal').style.display = 'flex';
}

function openAppointmentModal() {
    document.getElementById('appointment-modal-title').textContent = '新增预约';
    document.getElementById('appointment-form').reset();
    document.getElementById('appointment-id').value = '';
    updatePetSelects();
    
    const now = new Date();
    now.setMinutes(Math.ceil(now.getMinutes() / 30) * 30);
    document.getElementById('appointment-time').value = now.toISOString().slice(0, 16);
    
    document.getElementById('appointment-service').onchange = function() {
        document.getElementById('appointment-price').value = servicePrices[this.value] || '';
    };
    
    document.getElementById('appointment-modal').style.display = 'flex';
}

function openServiceModal(appointmentId, petId, serviceType, price) {
    document.getElementById('service-form').reset();
    document.getElementById('service-appointment-id').value = appointmentId;
    document.getElementById('service-pet-id').value = petId;
    document.getElementById('service-type').value = serviceType;
    document.getElementById('service-price').value = price;
    
    const now = new Date();
    document.getElementById('service-completed-time').value = now.toISOString().slice(0, 16);
    
    document.getElementById('service-modal').style.display = 'flex';
}

function closeModal(modalId) {
    document.getElementById(modalId).style.display = 'none';
}

async function saveCustomer(event) {
    event.preventDefault();
    const id = document.getElementById('customer-id').value;
    const data = {
        name: document.getElementById('customer-name').value,
        phone: document.getElementById('customer-phone').value
    };

    if (id) {
        await apiCall(`/api/customers/${id}`, 'PUT', data);
    } else {
        await apiCall('/api/customers', 'POST', data);
    }

    closeModal('customer-modal');
    loadCustomers();
}

async function savePet(event) {
    event.preventDefault();
    const id = document.getElementById('pet-id').value;
    const data = {
        customer_id: parseInt(document.getElementById('pet-customer').value),
        name: document.getElementById('pet-name').value,
        type: document.getElementById('pet-type').value,
        breed: document.getElementById('pet-breed').value
    };

    if (id) {
        await apiCall(`/api/pets/${id}`, 'PUT', data);
    } else {
        await apiCall('/api/pets', 'POST', data);
    }

    closeModal('pet-modal');
    loadPets();
    loadCustomers();
}

async function saveAppointment(event) {
    event.preventDefault();
    const id = document.getElementById('appointment-id').value;
    const data = {
        pet_id: parseInt(document.getElementById('appointment-pet').value),
        service_type: document.getElementById('appointment-service').value,
        appointment_time: document.getElementById('appointment-time').value,
        price: parseInt(document.getElementById('appointment-price').value)
    };

    if (id) {
        await apiCall(`/api/appointments/${id}`, 'PUT', data);
    } else {
        await apiCall('/api/appointments', 'POST', data);
    }

    closeModal('appointment-modal');
    loadAppointments();
    loadTodayAppointments();
}

async function saveService(event) {
    event.preventDefault();
    const data = {
        appointment_id: parseInt(document.getElementById('service-appointment-id').value),
        pet_id: parseInt(document.getElementById('service-pet-id').value),
        service_type: document.getElementById('service-type').value,
        price: parseInt(document.getElementById('service-price').value),
        completed_time: document.getElementById('service-completed-time').value,
        employee_note: document.getElementById('service-note').value
    };

    await apiCall('/api/services', 'POST', data);

    closeModal('service-modal');
    loadTodayAppointments();
    loadAppointments();
    loadServices();
}

async function editCustomer(id) {
    const customer = customers.find(c => c.id === id);
    if (!customer) return;

    document.getElementById('customer-modal-title').textContent = '编辑客户';
    document.getElementById('customer-id').value = customer.id;
    document.getElementById('customer-name').value = customer.name;
    document.getElementById('customer-phone').value = customer.phone;
    document.getElementById('customer-modal').style.display = 'flex';
}

async function editAppointment(id) {
    const apt = appointments.find(a => a.id === id);
    if (!apt) return;

    document.getElementById('appointment-modal-title').textContent = '编辑预约';
    document.getElementById('appointment-id').value = apt.id;
    updatePetSelects();
    document.getElementById('appointment-pet').value = apt.pet_id;
    document.getElementById('appointment-service').value = apt.service_type;
    document.getElementById('appointment-time').value = apt.appointment_time.replace(' ', 'T').slice(0, 16);
    document.getElementById('appointment-price').value = apt.price;
    document.getElementById('appointment-modal').style.display = 'flex';
}

async function deleteCustomer(id) {
    if (!confirm('确定删除此客户吗？相关宠物也会被移除。')) return;
    await apiCall(`/api/customers/${id}`, 'DELETE');
    loadCustomers();
    loadPets();
}

async function deleteAppointment(id) {
    if (!confirm('确定删除此预约吗？')) return;
    await apiCall(`/api/appointments/${id}`, 'DELETE');
    loadAppointments();
    loadTodayAppointments();
}

function formatPrice(fen) {
    return (fen / 100).toFixed(2) + ' 元';
}

function formatTime(timeStr) {
    const date = new Date(timeStr);
    return date.toLocaleString('zh-CN', {
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
    });
}

window.onclick = function(event) {
    if (event.target.classList.contains('modal')) {
        event.target.style.display = 'none';
    }
};
