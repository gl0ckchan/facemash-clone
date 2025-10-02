const API_BASE = '/api';
const STATIC_BASE = '/images';

let currentPhoto1 = '';
let currentPhoto2 = '';
let isLoading = false;
let currentVoteInProgress = false;

function showError(message) {
    const errorDiv = document.getElementById('errorMessage');
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    setTimeout(() => {
        errorDiv.style.display = 'none';
    }, 5000);
}

async function loadPhotos() {
    if (isLoading) return;

    isLoading = true;

    document.getElementById('img1').style.display = 'none';
    document.getElementById('img2').style.display = 'none';
    document.getElementById('loading1').style.display = 'block';
    document.getElementById('loading2').style.display = 'block';
    document.getElementById('photo1').classList.add('loading');
    document.getElementById('photo2').classList.add('loading');

    document.getElementById('photo1').onclick = null;
    document.getElementById('photo2').onclick = null;

    try {
        const photos = await getTwoRandomPhotos();

        if (!photos || !photos[0] || !photos[1]) {
            throw new Error('Не удалось получить фото с сервера');
        }

        currentPhoto1 = photos[0];
        currentPhoto2 = photos[1];

        await Promise.all([
            loadImage(`${STATIC_BASE}/${currentPhoto1}`, 'img1', 'loading1'),
            loadImage(`${STATIC_BASE}/${currentPhoto2}`, 'img2', 'loading2')
        ]);

        document.getElementById('photo1').onclick = () => vote(currentPhoto1, currentPhoto2);
        document.getElementById('photo2').onclick = () => vote(currentPhoto2, currentPhoto1);

        document.getElementById('photo1').classList.remove('loading');
        document.getElementById('photo2').classList.remove('loading');

    } catch (error) {
        console.error('Ошибка загрузки фото:', error);
        showError('Ошибка загрузки фото: ' + error.message);

        document.getElementById('loading1').textContent = 'Ошибка загрузки';
        document.getElementById('loading2').textContent = 'Ошибка загрузки';
    } finally {
        isLoading = false;
    }
}

async function getTwoRandomPhotos() {
    try {
        const photos = new Set();
        let attempts = 0;
        const maxAttempts = 10;

        while (photos.size < 2 && attempts < maxAttempts) {
            try {
                const photo = await getRandomPhoto();
                if (photo) {
                    photos.add(photo);
                }
            } catch (error) {
                console.warn('Ошибка при получении фото, пробуем еще:', error);
            }
            attempts++;
        }

        const uniquePhotos = Array.from(photos);

        if (uniquePhotos.length < 2) {
            throw new Error(`Не удалось получить 2 уникальные фото. Получено: ${uniquePhotos.length}`);
        }

        return uniquePhotos;

    } catch (error) {
        console.error('Ошибка в getTwoRandomPhotos:', error);
        throw error;
    }
}

async function getRandomPhoto() {
    try {
        const response = await fetch(`${API_BASE}/v1/photo`);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        const data = await response.json();

        if (data.Photo) {
            return data.Photo;
        } else if (data.photo) {
            return data.photo;
        } else if (data.filename) {
            return data.filename;
        } else if (data.name) {
            return data.name;
        } else {
            throw new Error('Неизвестная структура ответа от API');
        }
    } catch (error) {
        console.error('Ошибка в getRandomPhoto:', error);
        throw error;
    }
}

function loadImage(src, imgId, loadingId) {
    return new Promise((resolve, reject) => {
        const img = document.getElementById(imgId);
        const loading = document.getElementById(loadingId);

        img.onload = null;
        img.onerror = null;
        img.src = '';

        img.onload = function() {
            img.style.display = 'block';
            loading.style.display = 'none';
            resolve();
        };

        img.onerror = function() {
            loading.textContent = 'Ошибка загрузки';
            reject(new Error(`Не удалось загрузить изображение: ${src}`));
        };

        img.src = src;

        if (img.complete) {
            img.style.display = 'block';
            loading.style.display = 'none';
            resolve();
        }
    });
}

async function vote(winnerPhoto, loserPhoto) {
    if (currentVoteInProgress || !winnerPhoto || !loserPhoto) {
        return;
    }

    currentVoteInProgress = true;

    try {
        document.getElementById('photo1').classList.add('loading');
        document.getElementById('photo2').classList.add('loading');

        const response = await fetch(`${API_BASE}/v1/vote`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                winner: winnerPhoto,
                loser: loserPhoto
            })
        });

        if (!response.ok) {
            throw new Error('Ошибка при голосовании');
        }

        console.log('Голосование успешно');

        await loadPhotos();

    } catch (error) {
        console.error('Ошибка голосования:', error);
        showError('Ошибка при голосовании: ' + error.message);

        document.getElementById('photo1').classList.remove('loading');
        document.getElementById('photo2').classList.remove('loading');
    } finally {
        currentVoteInProgress = false;
    }
}

loadPhotos();
